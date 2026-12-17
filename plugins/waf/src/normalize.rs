//! Bounded, in-place, `no_std` multi-layer request normalization for WAF inspection views.
//!
//! Every transformation in this module is strictly non-increasing in output length,
//! guaranteeing immunity to encoding bombs and exponential expansion without heap allocation
//! or panicking slice indexing.

/// Normalization options controlling which decoding layers run on a view.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct NormalizeOptions {
    /// Maximum URL percent-decoding passes (capped at 2).
    pub max_url_passes: u8,
    /// Convert `+` to ASCII space `' '` (for query strings and form bodies).
    pub plus_to_space: bool,
    /// Decode common HTML named, decimal, and hex entities.
    pub decode_html_entities: bool,
    /// Strip SQL inline comments (`/*...*/` -> space, preserving `/*!digits...*/` body tokens).
    pub strip_sql_comments: bool,
    /// Normalize backslashes `\` to `/` (for path/traversal inspection).
    pub normalize_backslashes: bool,
    /// Collapse consecutive ASCII whitespace into single spaces (or preserve `\n` for headers).
    pub collapse_whitespace: bool,
    /// Preserve `\n` as a line delimiter while collapsing horizontal spaces/tabs (headers view).
    pub preserve_newlines: bool,
    /// Collapse `//` and `/./` path segments.
    pub collapse_path_dots: bool,
    /// Resolve `/../` segments to produce a canonical path (clamping at `/`).
    pub resolve_parent_segments: bool,
}

impl NormalizeOptions {
    /// Query string normalization: 2-pass URL decode, `+`->space, HTML entities, SQL comments.
    pub const QUERY: Self = Self {
        max_url_passes: 2,
        plus_to_space: true,
        decode_html_entities: true,
        strip_sql_comments: true,
        normalize_backslashes: false,
        collapse_whitespace: true,
        preserve_newlines: false,
        collapse_path_dots: false,
        resolve_parent_segments: false,
    };

    /// Body normalization: 2-pass URL decode, `+`->space, HTML entities, SQL comments.
    pub const BODY: Self = Self {
        max_url_passes: 2,
        plus_to_space: true,
        decode_html_entities: true,
        strip_sql_comments: true,
        normalize_backslashes: false,
        collapse_whitespace: true,
        preserve_newlines: false,
        collapse_path_dots: false,
        resolve_parent_segments: false,
    };

    /// Header block normalization: 2-pass URL decode, HTML entities, preserve `\n` line boundaries.
    pub const HEADERS: Self = Self {
        max_url_passes: 2,
        plus_to_space: false,
        decode_html_entities: true,
        strip_sql_comments: false,
        normalize_backslashes: false,
        collapse_whitespace: true,
        preserve_newlines: true,
        collapse_path_dots: false,
        resolve_parent_segments: false,
    };

    /// Single header value normalization: 2-pass URL decode, HTML entities, collapse all
    /// whitespace (including decoded `\r`/`\n`) to spaces so encoded newlines cannot split values.
    pub const HEADER_VALUE: Self = Self {
        max_url_passes: 2,
        plus_to_space: false,
        decode_html_entities: true,
        strip_sql_comments: false,
        normalize_backslashes: false,
        collapse_whitespace: true,
        preserve_newlines: false,
        collapse_path_dots: false,
        resolve_parent_segments: false,
    };

    /// Decoded path normalization: preserves `..` segments for traversal rules while normalizing
    /// percent encoding, backslashes, `//`, and `/./`.
    pub const PATH_DECODED: Self = Self {
        max_url_passes: 2,
        plus_to_space: false,
        decode_html_entities: false,
        strip_sql_comments: false,
        normalize_backslashes: true,
        collapse_whitespace: false,
        preserve_newlines: false,
        collapse_path_dots: true,
        resolve_parent_segments: false,
    };

    /// Canonical path normalization: resolves `//`, `/./`, and `/../` safely.
    pub const PATH_CANONICAL: Self = Self {
        max_url_passes: 2,
        plus_to_space: false,
        decode_html_entities: false,
        strip_sql_comments: false,
        normalize_backslashes: true,
        collapse_whitespace: false,
        preserve_newlines: false,
        collapse_path_dots: true,
        resolve_parent_segments: true,
    };
}

/// Summary metadata produced by a bounded normalization run.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct NormalizeResult {
    /// Final valid byte length written into the output slice.
    pub len: usize,
    /// True if input exceeded the output buffer capacity and was truncated.
    pub truncated: bool,
    /// Number of URL percent-decoding passes that actually decoded at least one escape.
    pub url_decode_passes: u8,
    /// True if any null byte (`\0`, `%00`, or `&#0;`) was encountered and removed.
    pub had_null_byte: bool,
    /// True if any `..` path traversal segment was seen during path normalization.
    pub had_traversal: bool,
}

#[inline]
fn at(buf: &[u8], idx: usize) -> u8 {
    buf.get(idx).copied().unwrap_or(0)
}

#[inline]
fn set(buf: &mut [u8], idx: usize, val: u8) {
    if let Some(slot) = buf.get_mut(idx) {
        *slot = val;
    }
}

/// Normalize `input` into `out` according to `options`, strictly bounded by `out.len()`.
pub fn normalize_into(input: &[u8], out: &mut [u8], options: NormalizeOptions) -> NormalizeResult {
    let mut result = NormalizeResult {
        len: 0,
        truncated: false,
        url_decode_passes: 0,
        had_null_byte: false,
        had_traversal: false,
    };
    if input.is_empty() || out.is_empty() {
        result.truncated = !input.is_empty();
        return result;
    }

    let copy_len = if input.len() > out.len() {
        result.truncated = true;
        out.len()
    } else {
        input.len()
    };

    // Fast single-pass path when no path-segment resolution is requested and the input
    // contains no URL-encoding, HTML-entity, or SQL-comment triggers.
    if !options.collapse_path_dots && !options.resolve_parent_segments {
        if let (Some(src), Some(dst)) = (input.get(..copy_len), out.get_mut(..copy_len)) {
            if let Some((fast_len, saw_null)) = try_normalize_single_pass(src, dst, options) {
                result.len = fast_len;
                result.had_null_byte = saw_null;
                return result;
            }
        }
    }

    let mut has_pct = false;
    let mut has_plus = false;
    let mut has_amp = false;
    let mut has_slash_star = false;
    if let (Some(dst), Some(src)) = (out.get_mut(..copy_len), input.get(..copy_len)) {
        let mut prev = 0_u8;
        for (d, &s) in dst.iter_mut().zip(src.iter()) {
            *d = s;
            if s == b'%' {
                has_pct = true;
            } else if s == b'+' {
                has_plus = true;
            } else if s == b'&' {
                has_amp = true;
            } else if s == b'*' && prev == b'/' {
                has_slash_star = true;
            }
            prev = s;
        }
    }
    let mut len = copy_len;

    // 1. Bounded URL percent-decoding (up to 2 passes) + optional '+' -> ' '.
    let max_passes = if options.max_url_passes > 2 {
        2
    } else {
        options.max_url_passes
    };
    let mut pass = 0_u8;
    if has_pct || (options.plus_to_space && has_plus) {
        while pass < max_passes {
            let Some(slice) = out.get_mut(..len) else {
                break;
            };
            let (new_len, changed) = url_decode_in_place(slice, options.plus_to_space && pass == 0);
            len = new_len;
            if changed {
                result.url_decode_passes += 1;
            } else {
                break;
            }
            pass += 1;
        }
    }

    // 2. HTML entity decoding (strictly shrinking, in-place).
    let mut html_ran = false;
    if options.decode_html_entities && (has_amp || result.url_decode_passes > 0) {
        html_ran = true;
        if let Some(slice) = out.get_mut(..len) {
            let (new_len, saw_null) = decode_html_entities_in_place(slice);
            len = new_len;
            if saw_null {
                result.had_null_byte = true;
            }
        }
    }

    // 3. SQL inline comment stripping (strictly shrinking, in-place).
    if options.strip_sql_comments && (has_slash_star || result.url_decode_passes > 0 || html_ran) {
        if let Some(slice) = out.get_mut(..len) {
            len = strip_sql_comments_in_place(slice);
        }
    }

    // 4. Null-byte removal, optional backslash->slash, ASCII lowercase, whitespace collapsing.
    if let Some(slice) = out.get_mut(..len) {
        let (new_len, saw_null) = fold_and_clean_in_place(
            slice,
            options.normalize_backslashes,
            options.collapse_whitespace,
            options.preserve_newlines,
        );
        len = new_len;
        if saw_null {
            result.had_null_byte = true;
        }
    }

    // 5. Path normalization (`//`, `/./`, and optional `/../` resolution).
    if options.collapse_path_dots || options.resolve_parent_segments {
        if let Some(slice) = out.get_mut(..len) {
            let (new_len, had_traversal) =
                normalize_path_segments_in_place(slice, options.resolve_parent_segments);
            len = new_len;
            result.had_traversal = had_traversal;
        }
    }

    result.len = len;
    result
}

/// Fast single-pass normalization for inputs without `%`, `+` (when enabled), `&` (when enabled),
/// or `/*` (when enabled). Returns `None` to fall back to the multi-pass pipeline on any trigger.
fn try_normalize_single_pass(
    src: &[u8],
    dst: &mut [u8],
    options: NormalizeOptions,
) -> Option<(usize, bool)> {
    let check_pct = options.max_url_passes > 0;
    let check_plus = options.plus_to_space && options.max_url_passes > 0;
    let check_amp = options.decode_html_entities;
    let check_comment = options.strip_sql_comments;
    let norm_bs = options.normalize_backslashes;
    let collapse_ws = options.collapse_whitespace;
    let preserve_nl = options.preserve_newlines;

    let mut write = 0_usize;
    let mut saw_null = false;
    let mut prev_space = false;
    let mut prev_slash = false;

    for &raw in src {
        if (check_pct && raw == b'%')
            || (check_plus && raw == b'+')
            || (check_amp && raw == b'&')
            || (check_comment && prev_slash && raw == b'*')
        {
            return None;
        }
        prev_slash = raw == b'/';

        if raw == 0 {
            saw_null = true;
            continue;
        }
        let b = if norm_bs && raw == b'\\' {
            b'/'
        } else {
            raw.to_ascii_lowercase()
        };
        if collapse_ws {
            if preserve_nl && b == b'\n' {
                if let Some(slot) = dst.get_mut(write) {
                    *slot = b'\n';
                    write += 1;
                }
                prev_space = false;
                continue;
            }
            if is_ascii_ws(b) {
                if !prev_space {
                    if let Some(slot) = dst.get_mut(write) {
                        *slot = b' ';
                        write += 1;
                    }
                    prev_space = true;
                }
                continue;
            }
            prev_space = false;
        }
        if let Some(slot) = dst.get_mut(write) {
            *slot = b;
            write += 1;
        }
    }

    Some((write, saw_null))
}

/// Convenience wrapper for canonical path normalization (`//`, `\`, `/./`, `/../`).
#[allow(dead_code)]
pub fn normalize_path(input: &[u8], out: &mut [u8]) -> NormalizeResult {
    normalize_into(input, out, NormalizeOptions::PATH_CANONICAL)
}

/// Convenience wrapper for query normalization.
#[allow(dead_code)]
pub fn normalize_query(input: &[u8], out: &mut [u8]) -> NormalizeResult {
    normalize_into(input, out, NormalizeOptions::QUERY)
}

/// Convenience wrapper for body normalization.
#[allow(dead_code)]
pub fn normalize_body(input: &[u8], out: &mut [u8]) -> NormalizeResult {
    normalize_into(input, out, NormalizeOptions::BODY)
}

/// Convenience wrapper for header normalization.
#[allow(dead_code)]
pub fn normalize_headers(input: &[u8], out: &mut [u8]) -> NormalizeResult {
    normalize_into(input, out, NormalizeOptions::HEADERS)
}

/// Perform one pass of URL percent-decoding in place.
/// Malformed `%` sequences are preserved literally without panicking.
fn url_decode_in_place(buf: &mut [u8], plus_to_space: bool) -> (usize, bool) {
    let len = buf.len();
    let mut read = 0_usize;
    let mut write = 0_usize;
    let mut changed = false;

    while read < len {
        let b = at(buf, read);
        if b == b'%' && read + 2 < len {
            if let (Some(hi), Some(lo)) = (hex_val(at(buf, read + 1)), hex_val(at(buf, read + 2))) {
                set(buf, write, (hi << 4) | lo);
                write += 1;
                read += 3;
                changed = true;
                continue;
            }
        } else if plus_to_space && b == b'+' {
            set(buf, write, b' ');
            write += 1;
            read += 1;
            continue;
        }
        set(buf, write, b);
        write += 1;
        read += 1;
    }

    (write, changed)
}

/// Decode common HTML named entities (`&lt;`, `&gt;`, `&quot;`, `&apos;`, `&amp;`, etc.)
/// as well as decimal (`&#NNN;`) and hex (`&#xHHH;`) entities in place.
fn decode_html_entities_in_place(buf: &mut [u8]) -> (usize, bool) {
    if !buf.contains(&b'&') {
        return (buf.len(), false);
    }
    let len = buf.len();
    let mut read = 0_usize;
    let mut write = 0_usize;
    let mut saw_null = false;

    while read < len {
        let b = at(buf, read);
        if b == b'&' {
            if let Some((decoded, consumed)) = parse_html_entity(buf.get(read..).unwrap_or(&[])) {
                if decoded == 0 {
                    saw_null = true;
                } else {
                    let mut utf8 = [0_u8; 4];
                    let encoded = encode_codepoint(decoded, &mut utf8);
                    if write + encoded.len() <= read + consumed {
                        for &eb in encoded {
                            set(buf, write, eb);
                            write += 1;
                        }
                    }
                }
                read += consumed;
                continue;
            }
        }
        set(buf, write, b);
        write += 1;
        read += 1;
    }

    (write, saw_null)
}

fn parse_html_entity(slice: &[u8]) -> Option<(u32, usize)> {
    if slice.len() < 4 || at(slice, 0) != b'&' {
        return None;
    }
    let scan_end = core::cmp::min(slice.len(), 12);
    let mut semi = None;
    let mut i = 1;
    while i < scan_end {
        let b = at(slice, i);
        if b == b';' {
            semi = Some(i);
            break;
        }
        if b == b'&' || b.is_ascii_whitespace() {
            return None;
        }
        i += 1;
    }
    let semi_pos = semi?;
    let body = slice.get(1..semi_pos)?;
    if body.is_empty() {
        return None;
    }
    let consumed = semi_pos + 1;

    if at(body, 0) == b'#' {
        if body.len() < 2 {
            return None;
        }
        let b1 = at(body, 1);
        if b1 == b'x' || b1 == b'X' {
            let digits = body.get(2..)?;
            if digits.is_empty() || digits.len() > 6 {
                return None;
            }
            let mut val = 0_u32;
            for &d in digits {
                let h = hex_val(d)?;
                val = (val << 4) | u32::from(h);
            }
            if val > 0x10_FFFF {
                return None;
            }
            return Some((val, consumed));
        } else {
            let digits = body.get(1..)?;
            if digits.is_empty() || digits.len() > 7 {
                return None;
            }
            let mut val = 0_u32;
            for &d in digits {
                if !d.is_ascii_digit() {
                    return None;
                }
                val = val.saturating_mul(10).saturating_add(u32::from(d - b'0'));
            }
            if val > 0x10_FFFF {
                return None;
            }
            return Some((val, consumed));
        }
    }

    let decoded = match_named_entity(body)?;
    Some((u32::from(decoded), consumed))
}

fn match_named_entity(name: &[u8]) -> Option<u8> {
    let mut lower = [0_u8; 10];
    if name.len() > lower.len() {
        return None;
    }
    for (dst, &src) in lower.iter_mut().zip(name.iter()) {
        *dst = src.to_ascii_lowercase();
    }
    match lower.get(..name.len())? {
        b"lt" => Some(b'<'),
        b"gt" => Some(b'>'),
        b"quot" => Some(b'"'),
        b"apos" => Some(b'\''),
        b"amp" => Some(b'&'),
        b"sol" => Some(b'/'),
        b"bsol" => Some(b'\\'),
        b"colon" => Some(b':'),
        b"semi" => Some(b';'),
        b"lpar" => Some(b'('),
        b"rpar" => Some(b')'),
        b"nbsp" | b"tab" | b"newline" => Some(b' '),
        _ => None,
    }
}

fn encode_codepoint(cp: u32, out: &mut [u8; 4]) -> &[u8] {
    if cp <= 0x7F {
        out[0] = cp as u8;
        out.get(..1).unwrap_or(&[])
    } else if cp <= 0x7FF {
        out[0] = 0xC0 | ((cp >> 6) as u8);
        out[1] = 0x80 | ((cp & 0x3F) as u8);
        out.get(..2).unwrap_or(&[])
    } else if (0xD800..=0xDFFF).contains(&cp) || cp > 0x10_FFFF {
        out[0] = b' ';
        out.get(..1).unwrap_or(&[])
    } else if cp <= 0xFFFF {
        out[0] = 0xE0 | ((cp >> 12) as u8);
        out[1] = 0x80 | (((cp >> 6) & 0x3F) as u8);
        out[2] = 0x80 | ((cp & 0x3F) as u8);
        out.get(..3).unwrap_or(&[])
    } else {
        out[0] = 0xF0 | ((cp >> 18) as u8);
        out[1] = 0x80 | (((cp >> 12) & 0x3F) as u8);
        out[2] = 0x80 | (((cp >> 6) & 0x3F) as u8);
        out[3] = 0x80 | ((cp & 0x3F) as u8);
        out.as_slice()
    }
}

/// Strip SQL inline comments in place:
/// - `/*...*/` -> single space `' '`
/// - MySQL conditional comments `/*!50000UNION*/` or `/*!UNION*/` -> `' '` + inner + `' '`
fn strip_sql_comments_in_place(buf: &mut [u8]) -> usize {
    let len = buf.len();
    if len < 4 {
        return len;
    }
    let mut has_comment = false;
    let mut i = 0;
    while i + 1 < len {
        if at(buf, i) == b'/' && at(buf, i + 1) == b'*' {
            has_comment = true;
            break;
        }
        i += 1;
    }
    if !has_comment {
        return len;
    }

    let mut read = 0_usize;
    let mut write = 0_usize;
    while read < len {
        if read + 1 < len && at(buf, read) == b'/' && at(buf, read + 1) == b'*' {
            let mut close = None;
            let mut j = read + 2;
            while j + 1 < len {
                if at(buf, j) == b'*' && at(buf, j + 1) == b'/' {
                    close = Some(j);
                    break;
                }
                j += 1;
            }
            if let Some(close_pos) = close {
                let inner_start = read + 2;
                if inner_start < close_pos && at(buf, inner_start) == b'!' {
                    let mut token_start = inner_start + 1;
                    while token_start < close_pos && at(buf, token_start).is_ascii_digit() {
                        token_start += 1;
                    }
                    set(buf, write, b' ');
                    write += 1;
                    let mut k = token_start;
                    while k < close_pos {
                        let c = at(buf, k);
                        set(buf, write, c);
                        write += 1;
                        k += 1;
                    }
                    set(buf, write, b' ');
                    write += 1;
                } else {
                    set(buf, write, b' ');
                    write += 1;
                }
                read = close_pos + 2;
                continue;
            } else {
                // No closing `*/` exists anywhere in the remainder: copy tail in O(N) and finish.
                while read < len {
                    let c = at(buf, read);
                    set(buf, write, c);
                    write += 1;
                    read += 1;
                }
                break;
            }
        }
        let c = at(buf, read);
        set(buf, write, c);
        write += 1;
        read += 1;
    }

    write
}

/// Remove null bytes, optionally convert `\` -> `/`, fold ASCII uppercase to lowercase,
/// and optionally collapse consecutive whitespace.
fn fold_and_clean_in_place(
    buf: &mut [u8],
    normalize_backslashes: bool,
    collapse_whitespace: bool,
    preserve_newlines: bool,
) -> (usize, bool) {
    let len = buf.len();
    let mut read = 0_usize;
    let mut write = 0_usize;
    let mut saw_null = false;
    let mut prev_space = false;

    while read < len {
        let mut b = at(buf, read);
        read += 1;
        if b == 0 {
            saw_null = true;
            continue;
        }
        if normalize_backslashes && b == b'\\' {
            b = b'/';
        } else {
            b = b.to_ascii_lowercase();
        }
        if collapse_whitespace {
            if preserve_newlines && b == b'\n' {
                set(buf, write, b'\n');
                write += 1;
                prev_space = false;
                continue;
            }
            if is_ascii_ws(b) {
                if !prev_space {
                    set(buf, write, b' ');
                    write += 1;
                    prev_space = true;
                }
                continue;
            }
            prev_space = false;
        }
        set(buf, write, b);
        write += 1;
    }

    (write, saw_null)
}

/// Normalize path segments in place (`//`, `/./`, and optional `/../`).
///
/// Uses backward slash scanning for `..` popping so depth is unbounded and total
/// time is strictly O(N) with O(1) stack space.
fn normalize_path_segments_in_place(buf: &mut [u8], resolve_parent: bool) -> (usize, bool) {
    let len = buf.len();
    if len == 0 {
        return (0, false);
    }
    let leading_slash = at(buf, 0) == b'/';
    let trailing_slash = len > 1 && at(buf, len - 1) == b'/';
    let root_len = if leading_slash { 1 } else { 0 };

    let mut write = 0_usize;
    let mut had_traversal = false;

    if leading_slash {
        set(buf, 0, b'/');
        write = 1;
    }

    let mut read = root_len;
    while read < len {
        while read < len && at(buf, read) == b'/' {
            read += 1;
        }
        if read >= len {
            break;
        }
        let seg_start = read;
        while read < len && at(buf, read) != b'/' {
            read += 1;
        }
        let seg_len = read - seg_start;

        if seg_len == 1 && at(buf, seg_start) == b'.' {
            continue;
        }

        if seg_len == 2 && at(buf, seg_start) == b'.' && at(buf, seg_start + 1) == b'.' {
            had_traversal = true;
            if resolve_parent {
                if write > root_len {
                    // Scan backward to the preceding '/' (or clamp at `root_len`).
                    let mut pos = write;
                    while pos > root_len {
                        pos -= 1;
                        if at(buf, pos) == b'/' {
                            break;
                        }
                    }
                    write = pos;
                }
                continue;
            }
        }

        let need_sep = write > root_len;
        if need_sep {
            set(buf, write, b'/');
            write += 1;
        }
        let mut k = 0;
        while k < seg_len {
            let c = at(buf, seg_start + k);
            set(buf, write, c);
            write += 1;
            k += 1;
        }
    }

    if trailing_slash && write > 0 && at(buf, write - 1) != b'/' && write < len {
        set(buf, write, b'/');
        write += 1;
    }
    if write == 0 && leading_slash {
        set(buf, 0, b'/');
        write = 1;
    }

    (write, had_traversal)
}

#[inline]
fn is_ascii_ws(b: u8) -> bool {
    matches!(b, b' ' | b'\t' | b'\r' | b'\n' | 0x0b | 0x0c)
}

#[inline]
fn hex_val(b: u8) -> Option<u8> {
    match b {
        b'0'..=b'9' => Some(b - b'0'),
        b'a'..=b'f' => Some(b - b'a' + 10),
        b'A'..=b'F' => Some(b - b'A' + 10),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn double_url_decoding_and_plus_space() {
        let mut buf = [0_u8; 256];
        let res = normalize_query(b"q=UNION+%2553%2545%254c%2545%2543%2554+1", &mut buf);
        assert_eq!(&buf[..res.len], b"q=union select 1");
        assert_eq!(res.url_decode_passes, 2);
        assert!(!res.truncated);
    }

    #[test]
    fn malformed_percent_encoding_is_safe() {
        let mut buf = [0_u8; 64];
        let res = normalize_query(b"a=%ZZ%2&b=%", &mut buf);
        assert_eq!(&buf[..res.len], b"a=%zz%2&b=%");
    }

    #[test]
    fn html_entities_named_decimal_and_hex() {
        let mut buf = [0_u8; 256];
        let res = normalize_query(
            b"&lt;script&gt;&#60;img&#x20;onerror=&#34;alert(1)&#x22;&gt;&amp;&apos;",
            &mut buf,
        );
        assert_eq!(&buf[..res.len], b"<script><img onerror=\"alert(1)\">&'");
    }

    #[test]
    fn sql_inline_and_mysql_conditional_comments() {
        let mut buf = [0_u8; 256];
        let res = normalize_query(
            b"1+UNION/**/SELECT+/*!50000password*/+FROM/*x*/users",
            &mut buf,
        );
        assert_eq!(&buf[..res.len], b"1 union select password from users");

        let res2 = normalize_query(b"/*!50000UNION*/ /*!50000SELECT*/ 1", &mut buf);
        assert_eq!(&buf[..res2.len], b" union select 1");
    }

    #[test]
    fn null_bytes_removed_from_raw_percent_and_entity() {
        let mut buf = [0_u8; 128];
        let res = normalize_query(b"a\0b%00c&#0;d", &mut buf);
        assert_eq!(&buf[..res.len], b"abcd");
        assert!(res.had_null_byte);
    }

    #[test]
    fn path_normalization_resolves_dots_slashes_and_backslashes() {
        let mut buf = [0_u8; 128];
        let res = normalize_path(b"/a//./b/../.git\\config", &mut buf);
        assert_eq!(&buf[..res.len], b"/a/.git/config");
        assert!(res.had_traversal);

        let res2 = normalize_path(b"/../../../etc/passwd", &mut buf);
        assert_eq!(&buf[..res2.len], b"/etc/passwd");
        assert!(res2.had_traversal);

        let res3 = normalize_into(
            b"/%252e%252e\\secret",
            &mut buf,
            NormalizeOptions::PATH_DECODED,
        );
        assert_eq!(&buf[..res3.len], b"/../secret");
        assert!(res3.had_traversal);
    }

    #[test]
    fn encoding_bomb_is_strictly_bounded() {
        let bomb = [b'%'; 1024];
        let mut buf = [0_u8; 64];
        let res = normalize_query(&bomb, &mut buf);
        assert_eq!(res.len, 64);
        assert!(res.truncated);
    }

    #[test]
    fn unclosed_sql_comments_run_in_linear_time() {
        let input = b"/*a".repeat(21_845); // ~64 KiB of unclosed `/*` with zero `*/`
        let mut out = vec![0_u8; input.len()];
        let start = std::time::Instant::now();
        let res = normalize_body(&input, &mut out);
        assert_eq!(res.len, input.len());
        assert_eq!(&out[..res.len], &input[..]);
        assert!(
            start.elapsed().as_millis() < 200,
            "unclosed /* took too long: {:?}",
            start.elapsed()
        );
    }

    #[test]
    fn deep_path_normalization_exceeding_128_segments_preserves_git() {
        let mut path = String::new();
        for _ in 0..128 {
            path.push_str("/a");
        }
        let mut expected = path.clone();
        path.push_str("/.git/x/../config");
        expected.push_str("/.git/config");

        let mut buf = [0_u8; 1024];
        let res = normalize_path(path.as_bytes(), &mut buf);
        assert_eq!(&buf[..res.len], expected.as_bytes());
        assert!(res.had_traversal);
    }

    #[test]
    fn single_pass_fast_path_matches_multi_pass_on_clean_and_mixed_inputs() {
        let cases: &[(&[u8], NormalizeOptions, &[u8], bool)] = &[
            (
                br#"{"User":"Alice","Msg":"Hello   World\t\nLine2"}"#,
                NormalizeOptions::BODY,
                br#"{"user":"alice","msg":"hello world\t\nline2"}"#,
                false,
            ),
            (
                b"Hello\0World   Foo\t\tBar",
                NormalizeOptions::BODY,
                b"helloworld foo bar",
                true,
            ),
            (
                b"Host:  Example.COM\nUser-Agent:   Foo\tBar\nX-Test: A\r\n",
                NormalizeOptions::HEADERS,
                b"host: example.com\nuser-agent: foo bar\nx-test: a \n",
                false,
            ),
            (
                b"clean/path/without/comment",
                NormalizeOptions::BODY,
                b"clean/path/without/comment",
                false,
            ),
            (
                b"SELECT/*c*/id+FROM+users%20&lt;ok&gt;",
                NormalizeOptions::BODY,
                b"select id from users <ok>",
                false,
            ),
        ];
        for (input, opts, expected, expected_null) in cases {
            let mut buf = [0_u8; 256];
            let res = normalize_into(input, &mut buf, *opts);
            assert_eq!(&buf[..res.len], *expected);
            assert_eq!(res.had_null_byte, *expected_null);
        }
    }
}
