//! Pure `no_std`, zero-dependency, linear-time Thompson NFA regex compiler and matcher.
//!
//! Guarantees `O(input.len() * state_count)` evaluation with zero backtracking,
//! zero heap allocation, zero recursion during matching, and zero function tables.

pub const MAX_PATTERN_BYTES: usize = 512;
pub const MAX_REGEX_STATES: usize = 256;
pub const MAX_REGEX_CLASSES: usize = 32;
pub const MAX_REPETITION: usize = 64;
pub const MAX_NESTING_DEPTH: usize = 16;

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum RegexError {
    EmptyPattern,
    PatternTooLong,
    UnsupportedBackreference,
    UnsupportedLookaround,
    UnsupportedSyntax,
    UnbalancedGroup,
    UnbalancedClass,
    InvalidEscape,
    InvalidQuantifier,
    ExcessiveRepetition,
    TooDeep,
    TooComplex,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(u8)]
pub enum Op {
    Match = 0,
    /// Match byte `a`; `b == 1` means ASCII case-insensitive.
    Byte = 1,
    /// Match any byte except `b'\n'`.
    Any = 2,
    /// Match byte via `CharClass` at index `a`.
    Class = 3,
    /// Unconditional epsilon jump to pc `b`.
    Jump = 4,
    /// Epsilon split to pc `a` (preferred) and pc `b`.
    Split = 5,
    /// Zero-width start-of-input assertion (`^`).
    AnchorStart = 6,
    /// Zero-width end-of-input assertion (`$`).
    AnchorEnd = 7,
    /// Zero-width ASCII word boundary (`\b`).
    WordBoundary = 8,
    /// Zero-width non-word boundary (`\B`).
    NotWordBoundary = 9,
}

/// Compact 4-byte NFA instruction.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[repr(C)]
pub struct Inst {
    pub op: Op,
    pub a: u8,
    pub b: u16,
}

impl Inst {
    pub const ZERO: Self = Self {
        op: Op::Match,
        a: 0,
        b: 0,
    };
}

/// 256-bit character class bitmap (32 bytes).
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct CharClass {
    pub bits: [u64; 4],
}

impl CharClass {
    pub const EMPTY: Self = Self { bits: [0; 4] };

    #[inline]
    pub fn set(&mut self, byte: u8) {
        self.bits[(byte >> 6) as usize] |= 1_u64 << (byte & 63);
    }

    #[inline]
    pub const fn contains(&self, byte: u8) -> bool {
        ((self.bits[(byte >> 6) as usize] >> (byte & 63)) & 1) != 0
    }

    pub fn invert(&mut self) {
        self.bits[0] = !self.bits[0];
        self.bits[1] = !self.bits[1];
        self.bits[2] = !self.bits[2];
        self.bits[3] = !self.bits[3];
    }

    pub fn add_range(&mut self, start: u8, end: u8, case_insensitive: bool) {
        let mut b = start;
        loop {
            self.set_byte(b, case_insensitive);
            if b == end {
                break;
            }
            b += 1;
        }
    }

    #[inline]
    pub fn set_byte(&mut self, b: u8, case_insensitive: bool) {
        self.set(b);
        if case_insensitive {
            if b.is_ascii_lowercase() {
                self.set(b.to_ascii_uppercase());
            } else if b.is_ascii_uppercase() {
                self.set(b.to_ascii_lowercase());
            }
        }
    }

    pub fn add_shorthand(&mut self, kind: u8) -> bool {
        match kind {
            b'd' => self.add_range(b'0', b'9', false),
            b'D' => {
                let mut tmp = Self::EMPTY;
                tmp.add_range(b'0', b'9', false);
                tmp.invert();
                self.union_with(&tmp);
            }
            b'w' => {
                self.add_range(b'0', b'9', false);
                self.add_range(b'A', b'Z', false);
                self.add_range(b'a', b'z', false);
                self.set(b'_');
            }
            b'W' => {
                let mut tmp = Self::EMPTY;
                tmp.add_shorthand(b'w');
                tmp.invert();
                self.union_with(&tmp);
            }
            b's' => {
                for &b in b" \t\r\n\x0b\x0c" {
                    self.set(b);
                }
            }
            b'S' => {
                let mut tmp = Self::EMPTY;
                tmp.add_shorthand(b's');
                tmp.invert();
                self.union_with(&tmp);
            }
            _ => return false,
        }
        true
    }

    fn union_with(&mut self, other: &Self) {
        self.bits[0] |= other.bits[0];
        self.bits[1] |= other.bits[1];
        self.bits[2] |= other.bits[2];
        self.bits[3] |= other.bits[3];
    }
}

/// Standalone compiled Thompson NFA regex.
#[derive(Clone, Copy, Debug)]
pub struct Regex {
    insts: [Inst; MAX_REGEX_STATES],
    inst_len: u16,
    classes: [CharClass; MAX_REGEX_CLASSES],
    class_len: u8,
    start_anchored: bool,
    start_bytes: CharClass,
    empty_match_possible: bool,
}

impl Regex {
    /// Compile a regex pattern into a linear-time Thompson NFA.
    pub fn compile(pattern: &[u8]) -> Result<Self, RegexError> {
        let mut regex = Self {
            insts: [Inst::ZERO; MAX_REGEX_STATES],
            inst_len: 0,
            classes: [CharClass::EMPTY; MAX_REGEX_CLASSES],
            class_len: 0,
            start_anchored: false,
            start_bytes: CharClass::EMPTY,
            empty_match_possible: false,
        };
        let (inst_len, class_len, start_anchored) =
            compile_into(pattern, &mut regex.insts, &mut regex.classes)?;
        regex.inst_len = inst_len;
        regex.class_len = class_len;
        regex.start_anchored = start_anchored;
        let (start_bytes, empty_match_possible) = compute_start_bytes(
            regex.insts.get(..inst_len as usize).unwrap_or(&[]),
            regex.classes.get(..usize::from(class_len)).unwrap_or(&[]),
        );
        regex.start_bytes = start_bytes;
        regex.empty_match_possible = empty_match_possible;
        Ok(regex)
    }

    /// Return compiled instruction slice (useful for build-time codegen and pooling).
    pub fn insts(&self) -> &[Inst] {
        self.insts.get(..self.inst_len as usize).unwrap_or(&[])
    }

    /// Return compiled character classes slice.
    pub fn classes(&self) -> &[CharClass] {
        self.classes.get(..self.class_len as usize).unwrap_or(&[])
    }

    /// Whether the compiled regex is strictly anchored to start of input (`^`).
    #[allow(dead_code)]
    pub const fn is_start_anchored(&self) -> bool {
        self.start_anchored
    }

    /// Sound 256-bit bitmap of all bytes that can begin a match.
    #[allow(dead_code)]
    pub const fn start_bytes(&self) -> CharClass {
        self.start_bytes
    }

    /// Whether the compiled regex can match the empty string.
    #[allow(dead_code)]
    pub const fn empty_match_possible(&self) -> bool {
        self.empty_match_possible
    }

    /// Return true if the pattern matches anywhere in `haystack`.
    pub fn is_match(&self, haystack: &[u8]) -> bool {
        eval_is_match_with_start(
            self.insts(),
            self.classes(),
            self.start_anchored,
            &self.start_bytes,
            self.empty_match_possible,
            haystack,
        )
    }

    /// Return the leftmost match `(start, end)` byte range in `haystack`, if any.
    pub fn find_first(&self, haystack: &[u8]) -> Option<(usize, usize)> {
        eval_find_first_with_start(
            self.insts(),
            self.classes(),
            self.start_anchored,
            &self.start_bytes,
            self.empty_match_possible,
            haystack,
            0,
        )
    }
}

/// Compute a 100% sound 256-bit bitmap of all bytes that can start a match from `pc = 0`,
/// plus a boolean indicating whether `Op::Match` is reachable via zero-width transitions alone.
pub fn compute_start_bytes(insts: &[Inst], classes: &[CharClass]) -> (CharClass, bool) {
    compute_start_bytes_from(insts, classes, 0)
}

pub(crate) fn compute_start_bytes_from(
    insts: &[Inst],
    classes: &[CharClass],
    start: usize,
) -> (CharClass, bool) {
    if start >= insts.len() || insts.len() > MAX_REGEX_STATES {
        return (CharClass::EMPTY, false);
    }
    let mut start_bytes = CharClass::EMPTY;
    let mut empty_match_possible = false;
    let mut visited = [0_u64; 4];
    let mut stack = [0_u8; MAX_REGEX_STATES];
    bit_set(&mut visited, start);
    stack[0] = start as u8;
    let mut sp = 1_usize;

    while sp > 0 {
        sp -= 1;
        let pc = stack.get(sp).copied().unwrap_or(0) as usize;
        let Some(&inst) = insts.get(pc) else {
            continue;
        };
        match inst.op {
            Op::Jump => {
                let target = inst.b as usize;
                if target < insts.len() && !bit_is_set(&visited, target) {
                    bit_set(&mut visited, target);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = target as u8;
                        sp += 1;
                    }
                }
            }
            Op::Split => {
                let t2 = inst.b as usize;
                let t1 = inst.a as usize;
                if t2 < insts.len() && !bit_is_set(&visited, t2) {
                    bit_set(&mut visited, t2);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = t2 as u8;
                        sp += 1;
                    }
                }
                if t1 < insts.len() && !bit_is_set(&visited, t1) {
                    bit_set(&mut visited, t1);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = t1 as u8;
                        sp += 1;
                    }
                }
            }
            Op::AnchorStart | Op::AnchorEnd | Op::WordBoundary | Op::NotWordBoundary => {
                let next_pc = pc + 1;
                if next_pc < insts.len() && !bit_is_set(&visited, next_pc) {
                    bit_set(&mut visited, next_pc);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = next_pc as u8;
                        sp += 1;
                    }
                }
            }
            Op::Byte => {
                start_bytes.set_byte(inst.a, inst.b != 0);
            }
            Op::Any => {
                let mut any = CharClass { bits: [!0_u64; 4] };
                any.bits[0] &= !(1_u64 << b'\n');
                start_bytes.union_with(&any);
            }
            Op::Class => {
                if let Some(cls) = classes.get(inst.a as usize) {
                    start_bytes.union_with(cls);
                }
            }
            Op::Match => {
                empty_match_possible = true;
                start_bytes = CharClass { bits: [!0_u64; 4] };
            }
        }
    }

    (start_bytes, empty_match_possible)
}

/// Compile `pattern` directly into caller-provided instruction and character-class buffers.
/// Returns `(inst_count, class_count, start_anchored)`.
pub fn compile_into(
    pattern: &[u8],
    insts_out: &mut [Inst],
    classes_out: &mut [CharClass],
) -> Result<(u16, u8, bool), RegexError> {
    if pattern.is_empty() {
        return Err(RegexError::EmptyPattern);
    }
    if pattern.len() > MAX_PATTERN_BYTES {
        return Err(RegexError::PatternTooLong);
    }

    let inst_cap = core::cmp::min(insts_out.len(), MAX_REGEX_STATES);
    let class_cap = core::cmp::min(classes_out.len(), MAX_REGEX_CLASSES);
    let mut compiler = Compiler {
        pattern,
        pos: 0,
        insts: insts_out,
        inst_len: 0,
        inst_cap,
        classes: classes_out,
        class_len: 0,
        class_cap,
        case_insensitive: false,
    };

    compiler.parse_alternation(0)?;
    if compiler.pos != pattern.len() {
        return Err(RegexError::UnbalancedGroup);
    }
    compiler.emit(Inst {
        op: Op::Match,
        a: 0,
        b: 0,
    })?;

    let start_anchored = compiler.inst_len > 0
        && compiler
            .insts
            .first()
            .is_some_and(|inst| inst.op == Op::AnchorStart);
    Ok((
        compiler.inst_len as u16,
        compiler.class_len as u8,
        start_anchored,
    ))
}

struct Compiler<'a> {
    pattern: &'a [u8],
    pos: usize,
    insts: &'a mut [Inst],
    inst_len: usize,
    inst_cap: usize,
    classes: &'a mut [CharClass],
    class_len: usize,
    class_cap: usize,
    case_insensitive: bool,
}

impl Compiler<'_> {
    fn peek(&self) -> Option<u8> {
        self.pattern.get(self.pos).copied()
    }

    fn take(&mut self) -> Option<u8> {
        let b = self.peek()?;
        self.pos += 1;
        Some(b)
    }

    fn emit(&mut self, inst: Inst) -> Result<usize, RegexError> {
        if self.inst_len >= self.inst_cap {
            return Err(RegexError::TooComplex);
        }
        let idx = self.inst_len;
        let slot = self.insts.get_mut(idx).ok_or(RegexError::TooComplex)?;
        *slot = inst;
        self.inst_len += 1;
        Ok(idx)
    }

    fn add_class(&mut self, class: CharClass) -> Result<u8, RegexError> {
        // Deduplicate identical character classes within the same regex.
        for i in 0..self.class_len {
            if self.classes.get(i).is_some_and(|c| *c == class) {
                return Ok(i as u8);
            }
        }
        if self.class_len >= self.class_cap {
            return Err(RegexError::TooComplex);
        }
        let idx = self.class_len;
        let slot = self.classes.get_mut(idx).ok_or(RegexError::TooComplex)?;
        *slot = class;
        self.class_len += 1;
        Ok(idx as u8)
    }

    /// Shift instructions in `[start..self.inst_len]` right by `shift` slots,
    /// relocating all internal `Jump` and `Split` targets >= `start` by `+shift`.
    fn shift_right(&mut self, start: usize, shift: usize) -> Result<(), RegexError> {
        if self.inst_len + shift > self.inst_cap {
            return Err(RegexError::TooComplex);
        }
        let old_len = self.inst_len;
        let mut i = old_len;
        while i > start {
            i -= 1;
            let mut inst = self.insts.get(i).copied().ok_or(RegexError::TooComplex)?;
            relocate_inst(&mut inst, start, shift as isize)?;
            let dst = self
                .insts
                .get_mut(i + shift)
                .ok_or(RegexError::TooComplex)?;
            *dst = inst;
        }
        self.inst_len += shift;
        Ok(())
    }

    /// Duplicate instructions in `[src_start..src_end]` to `self.inst_len`,
    /// relocating all internal targets by `+(dst_start - src_start)`.
    fn clone_range(&mut self, src_start: usize, src_end: usize) -> Result<usize, RegexError> {
        let count = src_end.saturating_sub(src_start);
        if self.inst_len + count > self.inst_cap {
            return Err(RegexError::TooComplex);
        }
        let dst_start = self.inst_len;
        let delta = (dst_start as isize) - (src_start as isize);
        let mut i = 0;
        while i < count {
            let mut inst = self
                .insts
                .get(src_start + i)
                .copied()
                .ok_or(RegexError::TooComplex)?;
            relocate_inst(&mut inst, src_start, delta)?;
            let dst = self
                .insts
                .get_mut(dst_start + i)
                .ok_or(RegexError::TooComplex)?;
            *dst = inst;
            i += 1;
        }
        self.inst_len += count;
        Ok(dst_start)
    }

    fn set_inst(&mut self, idx: usize, inst: Inst) -> Result<(), RegexError> {
        let slot = self.insts.get_mut(idx).ok_or(RegexError::TooComplex)?;
        *slot = inst;
        Ok(())
    }

    fn parse_alternation(&mut self, depth: usize) -> Result<(), RegexError> {
        if depth > MAX_NESTING_DEPTH {
            return Err(RegexError::TooDeep);
        }
        let alt_start = self.inst_len;
        self.parse_concat(depth)?;

        // Collect jumps from end of each branch to patch to the end of alternation.
        let mut branch_jumps = [0_usize; 32];
        let mut jump_count = 0_usize;

        while self.peek() == Some(b'|') {
            self.pos += 1;
            // Insert Split at `alt_start` pointing to branch1 (`alt_start + 1`) and branch2.
            self.shift_right(alt_start, 1)?;
            // Adjust previously recorded branch jumps since they shifted right by 1.
            for j in branch_jumps.iter_mut().take(jump_count) {
                *j += 1;
            }
            let jmp_idx = self.emit(Inst {
                op: Op::Jump,
                a: 0,
                b: 0,
            })?;
            if let Some(slot) = branch_jumps.get_mut(jump_count) {
                *slot = jmp_idx;
                jump_count += 1;
            } else {
                return Err(RegexError::TooComplex);
            }

            let rhs_start = self.inst_len;
            self.set_inst(
                alt_start,
                Inst {
                    op: Op::Split,
                    a: checked_u8(alt_start + 1)?,
                    b: rhs_start as u16,
                },
            )?;
            self.parse_concat(depth)?;
        }

        let end = self.inst_len;
        for &j in branch_jumps.iter().take(jump_count) {
            if let Some(slot) = self.insts.get_mut(j) {
                slot.b = end as u16;
            }
        }
        Ok(())
    }

    fn parse_concat(&mut self, depth: usize) -> Result<(), RegexError> {
        while let Some(b) = self.peek() {
            if b == b')' || b == b'|' {
                break;
            }
            self.parse_quantified(depth)?;
        }
        Ok(())
    }

    fn parse_quantified(&mut self, depth: usize) -> Result<(), RegexError> {
        let atom_start = self.inst_len;
        let quantifiable = self.parse_atom(depth)?;
        let atom_end = self.inst_len;

        // Check for quantifier immediately following atom.
        let Some(q) = self.peek() else {
            return Ok(());
        };
        let is_quant = matches!(q, b'*' | b'+' | b'?' | b'{');
        if !is_quant {
            return Ok(());
        }
        if !quantifiable {
            return Err(RegexError::InvalidQuantifier);
        }

        match q {
            b'*' => {
                self.pos += 1;
                let lazy = self.consume_lazy();
                self.apply_star(atom_start, lazy)?;
            }
            b'+' => {
                self.pos += 1;
                let lazy = self.consume_lazy();
                self.apply_plus(atom_start, lazy)?;
            }
            b'?' => {
                self.pos += 1;
                let lazy = self.consume_lazy();
                self.apply_question(atom_start, lazy)?;
            }
            b'{' => {
                let (min, max) = self.parse_repetition()?;
                let lazy = self.consume_lazy();
                self.apply_repetition(atom_start, atom_end, min, max, lazy)?;
            }
            _ => {}
        }

        // Reject chained quantifiers such as `a**` or `a+?+`.
        if matches!(self.peek(), Some(b'*' | b'+' | b'?' | b'{')) {
            return Err(RegexError::InvalidQuantifier);
        }
        Ok(())
    }

    fn consume_lazy(&mut self) -> bool {
        if self.peek() == Some(b'?') {
            self.pos += 1;
            true
        } else {
            false
        }
    }

    fn apply_star(&mut self, atom_start: usize, lazy: bool) -> Result<(), RegexError> {
        self.shift_right(atom_start, 1)?;
        let body_start = atom_start + 1;
        let jmp_idx = self.emit(Inst {
            op: Op::Jump,
            a: 0,
            b: atom_start as u16,
        })?;
        let after = jmp_idx + 1;
        let (a, b) = if lazy {
            (checked_u8(after)?, body_start as u16)
        } else {
            (checked_u8(body_start)?, after as u16)
        };
        self.set_inst(
            atom_start,
            Inst {
                op: Op::Split,
                a,
                b,
            },
        )?;
        Ok(())
    }

    fn apply_plus(&mut self, atom_start: usize, lazy: bool) -> Result<(), RegexError> {
        let after = self.inst_len + 1;
        let (a, b) = if lazy {
            (checked_u8(after)?, atom_start as u16)
        } else {
            (checked_u8(atom_start)?, after as u16)
        };
        self.emit(Inst {
            op: Op::Split,
            a,
            b,
        })?;
        Ok(())
    }

    fn apply_question(&mut self, atom_start: usize, lazy: bool) -> Result<(), RegexError> {
        self.shift_right(atom_start, 1)?;
        let body_start = atom_start + 1;
        let after = self.inst_len;
        let (a, b) = if lazy {
            (checked_u8(after)?, body_start as u16)
        } else {
            (checked_u8(body_start)?, after as u16)
        };
        self.set_inst(
            atom_start,
            Inst {
                op: Op::Split,
                a,
                b,
            },
        )?;
        Ok(())
    }

    fn parse_repetition(&mut self) -> Result<(usize, Option<usize>), RegexError> {
        // Consume '{'.
        self.pos += 1;
        let min = self.parse_uint()?;
        if min > MAX_REPETITION {
            return Err(RegexError::ExcessiveRepetition);
        }
        match self.peek() {
            Some(b'}') => {
                self.pos += 1;
                Ok((min, Some(min)))
            }
            Some(b',') => {
                self.pos += 1;
                if self.peek() == Some(b'}') {
                    self.pos += 1;
                    Ok((min, None))
                } else {
                    let max = self.parse_uint()?;
                    if self.take() != Some(b'}') {
                        return Err(RegexError::InvalidQuantifier);
                    }
                    if max > MAX_REPETITION || max < min {
                        return Err(RegexError::ExcessiveRepetition);
                    }
                    Ok((min, Some(max)))
                }
            }
            _ => Err(RegexError::InvalidQuantifier),
        }
    }

    fn parse_uint(&mut self) -> Result<usize, RegexError> {
        let start = self.pos;
        let mut val = 0_usize;
        while let Some(b) = self.peek() {
            if !b.is_ascii_digit() {
                break;
            }
            self.pos += 1;
            val = val.saturating_mul(10).saturating_add(usize::from(b - b'0'));
            if val > MAX_REPETITION + 1 {
                return Err(RegexError::ExcessiveRepetition);
            }
        }
        if self.pos == start {
            return Err(RegexError::InvalidQuantifier);
        }
        Ok(val)
    }

    fn apply_repetition(
        &mut self,
        atom_start: usize,
        atom_end: usize,
        min: usize,
        max: Option<usize>,
        lazy: bool,
    ) -> Result<(), RegexError> {
        match (min, max) {
            (0, Some(0)) => {
                // Zero repetitions: remove atom.
                self.inst_len = atom_start;
                Ok(())
            }
            (0, None) => self.apply_star(atom_start, lazy),
            (1, None) => self.apply_plus(atom_start, lazy),
            (0, Some(1)) => self.apply_question(atom_start, lazy),
            (1, Some(1)) => Ok(()),
            (0, Some(n)) => {
                // n >= 2 optional copies: wrap first copy as optional, then clone (n - 1) times.
                self.apply_question(atom_start, lazy)?;
                let opt_end = self.inst_len;
                for _ in 1..n {
                    self.clone_range(atom_start, opt_end)?;
                }
                Ok(())
            }
            (m, None) => {
                // m >= 2 mandatory copies, with `+` on the final copy.
                let mut last_start = atom_start;
                for _ in 1..m {
                    last_start = self.clone_range(atom_start, atom_end)?;
                }
                self.apply_plus(last_start, lazy)
            }
            (m, Some(n)) => {
                // m >= 1 mandatory copies, followed by (n - m) optional copies.
                for _ in 1..m {
                    self.clone_range(atom_start, atom_end)?;
                }
                let opt_count = n - m;
                if opt_count > 0 {
                    let first_opt = self.clone_range(atom_start, atom_end)?;
                    self.apply_question(first_opt, lazy)?;
                    let first_opt_end = self.inst_len;
                    for _ in 1..opt_count {
                        self.clone_range(first_opt, first_opt_end)?;
                    }
                }
                Ok(())
            }
        }
    }

    /// Parse a single regex atom. Returns `true` if the atom may be followed by a quantifier.
    fn parse_atom(&mut self, depth: usize) -> Result<bool, RegexError> {
        let Some(b) = self.take() else {
            return Err(RegexError::UnsupportedSyntax);
        };
        match b {
            b'*' | b'+' | b'?' | b'{' | b'}' => Err(RegexError::InvalidQuantifier),
            b')' => Err(RegexError::UnbalancedGroup),
            b']' => {
                // Literal ']' outside character class is allowed in PCRE/RE2.
                self.emit(Inst {
                    op: Op::Byte,
                    a: b']',
                    b: 0,
                })?;
                Ok(true)
            }
            b'.' => {
                self.emit(Inst {
                    op: Op::Any,
                    a: 0,
                    b: 0,
                })?;
                Ok(true)
            }
            b'^' => {
                self.emit(Inst {
                    op: Op::AnchorStart,
                    a: 0,
                    b: 0,
                })?;
                Ok(false)
            }
            b'$' => {
                self.emit(Inst {
                    op: Op::AnchorEnd,
                    a: 0,
                    b: 0,
                })?;
                Ok(false)
            }
            b'(' => self.parse_group(depth),
            b'[' => {
                self.parse_char_class()?;
                Ok(true)
            }
            b'\\' => self.parse_escape(),
            literal => {
                let ci = u16::from(self.case_insensitive && literal.is_ascii_alphabetic());
                self.emit(Inst {
                    op: Op::Byte,
                    a: if ci == 1 {
                        literal.to_ascii_lowercase()
                    } else {
                        literal
                    },
                    b: ci,
                })?;
                Ok(true)
            }
        }
    }

    fn parse_group(&mut self, depth: usize) -> Result<bool, RegexError> {
        if depth + 1 > MAX_NESTING_DEPTH {
            return Err(RegexError::TooDeep);
        }
        let saved_ci = self.case_insensitive;
        if self.peek() == Some(b'?') {
            self.pos += 1;
            match self.peek() {
                Some(b':') => {
                    self.pos += 1;
                }
                Some(b'=') | Some(b'!') => {
                    return Err(RegexError::UnsupportedLookaround);
                }
                Some(b'<') => {
                    // Reject lookbehind `(?<=`, `(?<!` and named groups.
                    return Err(RegexError::UnsupportedLookaround);
                }
                Some(b'i') | Some(b'-') => {
                    let mut enable = true;
                    let mut saw_flag = false;
                    while let Some(fb) = self.peek() {
                        match fb {
                            b'i' => {
                                self.pos += 1;
                                self.case_insensitive = enable;
                                saw_flag = true;
                            }
                            b'-' => {
                                self.pos += 1;
                                enable = false;
                            }
                            b')' => {
                                if !saw_flag {
                                    return Err(RegexError::UnsupportedSyntax);
                                }
                                self.pos += 1;
                                // Inline flag `(?i)` / `(?-i)` persists in current scope and is not quantifiable.
                                return Ok(false);
                            }
                            b':' => {
                                if !saw_flag {
                                    return Err(RegexError::UnsupportedSyntax);
                                }
                                self.pos += 1;
                                break;
                            }
                            _ => return Err(RegexError::UnsupportedSyntax),
                        }
                    }
                }
                _ => return Err(RegexError::UnsupportedSyntax),
            }
        }
        let start_inst = self.inst_len;
        self.parse_alternation(depth + 1)?;
        if self.take() != Some(b')') {
            return Err(RegexError::UnbalancedGroup);
        }
        self.case_insensitive = saved_ci;
        // Empty group `()` cannot be quantified safely without wasting transitions; allow only if non-empty or handle cleanly.
        Ok(self.inst_len > start_inst)
    }

    fn parse_char_class(&mut self) -> Result<(), RegexError> {
        let mut class = CharClass::EMPTY;
        let negated = if self.peek() == Some(b'^') {
            self.pos += 1;
            true
        } else {
            false
        };
        let mut first = true;
        let mut prev_literal: Option<u8> = None;

        while let Some(b) = self.take() {
            if b == b']' && !first {
                if let Some(prev) = prev_literal {
                    class.set_byte(prev, self.case_insensitive);
                }
                if negated {
                    class.invert();
                }
                let class_idx = self.add_class(class)?;
                self.emit(Inst {
                    op: Op::Class,
                    a: class_idx,
                    b: 0,
                })?;
                return Ok(());
            }
            first = false;

            if b == b'-' && prev_literal.is_some() && self.peek() != Some(b']') {
                let Some(start) = prev_literal.take() else {
                    return Err(RegexError::UnbalancedClass);
                };
                let end = self.parse_class_atom_byte()?;
                if end < start {
                    return Err(RegexError::UnbalancedClass);
                }
                class.add_range(start, end, self.case_insensitive);
                continue;
            }

            if let Some(prev) = prev_literal.take() {
                class.set_byte(prev, self.case_insensitive);
            }

            if b == b'\\' {
                let Some(esc) = self.take() else {
                    return Err(RegexError::InvalidEscape);
                };
                if class.add_shorthand(esc) {
                    continue;
                }
                let byte = self.decode_escape_byte(esc)?;
                prev_literal = Some(byte);
            } else {
                prev_literal = Some(b);
            }
        }

        Err(RegexError::UnbalancedClass)
    }

    fn parse_class_atom_byte(&mut self) -> Result<u8, RegexError> {
        let Some(b) = self.take() else {
            return Err(RegexError::UnbalancedClass);
        };
        if b == b'\\' {
            let Some(esc) = self.take() else {
                return Err(RegexError::InvalidEscape);
            };
            self.decode_escape_byte(esc)
        } else {
            Ok(b)
        }
    }

    fn parse_escape(&mut self) -> Result<bool, RegexError> {
        let Some(esc) = self.take() else {
            return Err(RegexError::InvalidEscape);
        };
        match esc {
            b'1'..=b'9' => Err(RegexError::UnsupportedBackreference),
            b'b' => {
                self.emit(Inst {
                    op: Op::WordBoundary,
                    a: 0,
                    b: 0,
                })?;
                Ok(false)
            }
            b'B' => {
                self.emit(Inst {
                    op: Op::NotWordBoundary,
                    a: 0,
                    b: 0,
                })?;
                Ok(false)
            }
            b'd' | b'D' | b'w' | b'W' | b's' | b'S' => {
                let mut class = CharClass::EMPTY;
                class.add_shorthand(esc);
                let idx = self.add_class(class)?;
                self.emit(Inst {
                    op: Op::Class,
                    a: idx,
                    b: 0,
                })?;
                Ok(true)
            }
            other => {
                let byte = self.decode_escape_byte(other)?;
                let ci = u16::from(self.case_insensitive && byte.is_ascii_alphabetic());
                self.emit(Inst {
                    op: Op::Byte,
                    a: if ci == 1 {
                        byte.to_ascii_lowercase()
                    } else {
                        byte
                    },
                    b: ci,
                })?;
                Ok(true)
            }
        }
    }

    fn decode_escape_byte(&mut self, esc: u8) -> Result<u8, RegexError> {
        match esc {
            b't' => Ok(b'\t'),
            b'r' => Ok(b'\r'),
            b'n' => Ok(b'\n'),
            b'f' => Ok(0x0c),
            b'v' => Ok(0x0b),
            b'x' => {
                let hi = self
                    .take()
                    .and_then(hex_nibble)
                    .ok_or(RegexError::InvalidEscape)?;
                let lo = self
                    .take()
                    .and_then(hex_nibble)
                    .ok_or(RegexError::InvalidEscape)?;
                Ok((hi << 4) | lo)
            }
            b'.' | b'\\' | b'+' | b'*' | b'?' | b'(' | b')' | b'[' | b']' | b'{' | b'}' | b'|'
            | b'^' | b'$' | b'/' | b'-' | b':' | b';' | b',' | b'!' | b'=' | b'<' | b'>' | b'_'
            | b'"' | b'\'' | b'`' | b'@' | b'#' | b'%' | b'&' | b'~' | b' ' => Ok(esc),
            _ => Err(RegexError::InvalidEscape),
        }
    }
}

fn relocate_inst(inst: &mut Inst, base: usize, delta: isize) -> Result<(), RegexError> {
    match inst.op {
        Op::Jump => {
            if usize::from(inst.b) >= base {
                let target = (inst.b as isize) + delta;
                if target < 0 || target >= MAX_REGEX_STATES as isize {
                    return Err(RegexError::TooComplex);
                }
                inst.b = target as u16;
            }
        }
        Op::Split => {
            if usize::from(inst.a) >= base {
                let target = (inst.a as isize) + delta;
                if target < 0 || target >= MAX_REGEX_STATES as isize {
                    return Err(RegexError::TooComplex);
                }
                inst.a = target as u8;
            }
            if usize::from(inst.b) >= base {
                let target = (inst.b as isize) + delta;
                if target < 0 || target >= MAX_REGEX_STATES as isize {
                    return Err(RegexError::TooComplex);
                }
                inst.b = target as u16;
            }
        }
        _ => {}
    }
    Ok(())
}

#[inline]
fn checked_u8(val: usize) -> Result<u8, RegexError> {
    if val >= MAX_REGEX_STATES {
        Err(RegexError::TooComplex)
    } else {
        Ok(val as u8)
    }
}

#[inline]
fn hex_nibble(b: u8) -> Option<u8> {
    match b {
        b'0'..=b'9' => Some(b - b'0'),
        b'a'..=b'f' => Some(b - b'a' + 10),
        b'A'..=b'F' => Some(b - b'A' + 10),
        _ => None,
    }
}

#[derive(Clone, Copy)]
enum StartScanner {
    None,
    Single(u8),
    Pair(u8, u8),
    Bitmap,
    All,
}

impl StartScanner {
    #[inline]
    fn from_class(cls: &CharClass) -> Self {
        let pop = cls.bits[0].count_ones()
            + cls.bits[1].count_ones()
            + cls.bits[2].count_ones()
            + cls.bits[3].count_ones();
        if pop == 0 {
            return Self::None;
        }
        if pop == 256 {
            return Self::All;
        }
        if pop == 1 || pop == 2 {
            let mut found = [0_u8; 2];
            let mut n = 0_usize;
            for (wi, &word) in cls.bits.iter().enumerate() {
                let mut w = word;
                while w != 0 {
                    let bit = w.trailing_zeros() as usize;
                    w &= w - 1;
                    if let Some(slot) = found.get_mut(n) {
                        *slot = ((wi << 6) | bit) as u8;
                        n += 1;
                    }
                }
            }
            return if n == 1 {
                Self::Single(found[0])
            } else {
                Self::Pair(found[0], found[1])
            };
        }
        Self::Bitmap
    }

    #[inline]
    fn next_pos(self, haystack: &[u8], from: usize, cls: &CharClass) -> usize {
        let Some(slice) = haystack.get(from..) else {
            return haystack.len();
        };
        match self {
            Self::None => haystack.len(),
            Self::All => from,
            Self::Single(b1) => match find_byte_swar(slice, b1) {
                Some(rel) => from + rel,
                None => haystack.len(),
            },
            Self::Pair(b1, b2) => match find_byte2_swar(slice, b1, b2) {
                Some(rel) => from + rel,
                None => haystack.len(),
            },
            Self::Bitmap => {
                let (chunks, tail) = slice.as_chunks::<8>();
                let mut offset = from;
                for chunk @ &[a, b, c, d, e, f, g, h] in chunks {
                    if cls.contains(a)
                        | cls.contains(b)
                        | cls.contains(c)
                        | cls.contains(d)
                        | cls.contains(e)
                        | cls.contains(f)
                        | cls.contains(g)
                        | cls.contains(h)
                    {
                        if let Some(i) = chunk.iter().position(|&b| cls.contains(b)) {
                            return offset + i;
                        }
                    }
                    offset += 8;
                }
                if let Some(i) = tail.iter().position(|&b| cls.contains(b)) {
                    return offset + i;
                }
                haystack.len()
            }
        }
    }
}

#[inline]
pub(crate) fn find_byte_swar(haystack: &[u8], needle: u8) -> Option<usize> {
    find_byte2_swar(haystack, needle, needle)
}

// Every zero byte sets its high bit. A borrow can also mark a later lane,
// so users taking more than the first hit must verify each candidate.
#[inline]
pub(crate) fn zero_byte_candidates(x: u64) -> u64 {
    x.wrapping_sub(0x0101_0101_0101_0101) & !x & 0x8080_8080_8080_8080
}

// Scan four words per loop to reduce Wasm cancellation checks on large
// windows. Little-endian lanes ensure the first set bit is the first hit,
// even when subtraction also marks a later byte via a borrow.
#[inline(always)]
pub(crate) fn find_byte2_swar(haystack: &[u8], b1: u8, b2: u8) -> Option<usize> {
    let m1 = u64::from_le_bytes([b1; 8]);
    let m2 = u64::from_le_bytes([b2; 8]);
    let matches = |word: &[u8; 8]| {
        let bytes = u64::from_le_bytes(*word);
        zero_byte_candidates(bytes ^ m1) | zero_byte_candidates(bytes ^ m2)
    };
    let (words, tail) = haystack.as_chunks::<8>();
    let (blocks, rest) = words.as_chunks::<4>();
    let mut offset = 0;
    for [a, b, c, d] in blocks {
        let lanes = [matches(a), matches(b), matches(c), matches(d)];
        if let [0, 0, 0, 0] = lanes {
            offset += 32;
            continue;
        }
        for marked in lanes {
            if marked != 0 {
                return Some(offset + (marked.trailing_zeros() >> 3) as usize);
            }
            offset += 8;
        }
    }
    for word in rest {
        let marked = matches(word);
        if marked != 0 {
            return Some(offset + (marked.trailing_zeros() >> 3) as usize);
        }
        offset += 8;
    }
    tail.iter()
        .position(|&byte| byte == b1 || byte == b2)
        .map(|i| offset + i)
}

/// Linear-time Thompson NFA boolean match (zero recursion, zero heap allocation).
#[allow(dead_code)]
pub fn eval_is_match(
    insts: &[Inst],
    classes: &[CharClass],
    start_anchored: bool,
    haystack: &[u8],
) -> bool {
    let (start_bytes, empty_match_possible) = compute_start_bytes(insts, classes);
    eval_is_match_with_start(
        insts,
        classes,
        start_anchored,
        &start_bytes,
        empty_match_possible,
        haystack,
    )
}

/// Linear-time Thompson NFA boolean match accelerated by precomputed `start_bytes`.
#[allow(dead_code)]
pub fn eval_is_match_with_start(
    insts: &[Inst],
    classes: &[CharClass],
    start_anchored: bool,
    start_bytes: &CharClass,
    empty_match_possible: bool,
    haystack: &[u8],
) -> bool {
    if insts.is_empty() || insts.len() > MAX_REGEX_STATES {
        return false;
    }
    if !empty_match_possible && haystack.is_empty() {
        return false;
    }

    let scanner = if empty_match_possible {
        StartScanner::All
    } else {
        StartScanner::from_class(start_bytes)
    };
    if matches!(scanner, StartScanner::None) {
        return false;
    }

    let match_pc = insts.len() - 1;
    let fast_match_pc = insts.get(match_pc).is_some_and(|i| i.op == Op::Match);

    let mut curr = [0_u64; 4];
    let mut stack = [0_u8; MAX_REGEX_STATES];
    let mut pos = 0_usize;

    while pos <= haystack.len() {
        if (curr[0] | curr[1] | curr[2] | curr[3]) == 0 {
            if start_anchored && pos > 0 {
                return false;
            }
            if !empty_match_possible && !start_anchored {
                pos = scanner.next_pos(haystack, pos, start_bytes);
                if pos >= haystack.len() {
                    return false;
                }
            }
        }

        let can_start_here = (pos == 0 || !start_anchored)
            && (empty_match_possible
                || haystack
                    .get(pos)
                    .copied()
                    .is_some_and(|b| start_bytes.contains(b)));
        if can_start_here {
            add_epsilon_closure(insts, haystack, pos, 0, &mut curr, &mut stack);
        }

        if (curr[0] | curr[1] | curr[2] | curr[3]) == 0 {
            if start_anchored {
                return false;
            }
            pos += 1;
            continue;
        }

        // Check if any active state is Match.
        if fast_match_pc {
            if bit_is_set(&curr, match_pc) {
                return true;
            }
        } else if has_match_state(insts, &curr) {
            return true;
        }

        if pos == haystack.len() {
            break;
        }

        let Some(&byte) = haystack.get(pos) else {
            break;
        };
        let mut next = [0_u64; 4];
        for (word_idx, &word) in curr.iter().enumerate() {
            let mut w = word;
            while w != 0 {
                let bit = w.trailing_zeros() as usize;
                w &= w - 1;
                let pc = (word_idx << 6) | bit;
                let Some(&inst) = insts.get(pc) else {
                    continue;
                };
                if inst_matches_byte(inst, classes, byte) && pc + 1 < insts.len() {
                    add_epsilon_closure(
                        insts,
                        haystack,
                        pos + 1,
                        (pc + 1) as u8,
                        &mut next,
                        &mut stack,
                    );
                }
            }
        }
        curr = next;
        pos += 1;
    }

    false
}

/// Linear-time Thompson NFA leftmost match finder returning `(start, end)` byte offsets.
#[allow(dead_code)]
pub fn eval_find_first(
    insts: &[Inst],
    classes: &[CharClass],
    start_anchored: bool,
    haystack: &[u8],
) -> Option<(usize, usize)> {
    let (start_bytes, empty_match_possible) = compute_start_bytes(insts, classes);
    eval_find_first_with_start(
        insts,
        classes,
        start_anchored,
        &start_bytes,
        empty_match_possible,
        haystack,
        0,
    )
}

/// Linear-time Thompson NFA leftmost match finder accelerated by precomputed `start_bytes`,
/// zero-copy start-offset buffer swapping, and optional `initial_pos` lower-bound hint.
pub fn eval_find_first_with_start(
    insts: &[Inst],
    classes: &[CharClass],
    start_anchored: bool,
    start_bytes: &CharClass,
    empty_match_possible: bool,
    haystack: &[u8],
    initial_pos: usize,
) -> Option<(usize, usize)> {
    if insts.is_empty() || insts.len() > MAX_REGEX_STATES {
        return None;
    }
    if !empty_match_possible && haystack.is_empty() {
        return None;
    }
    if start_anchored && initial_pos > 0 {
        return None;
    }

    let scanner = if empty_match_possible {
        StartScanner::All
    } else {
        StartScanner::from_class(start_bytes)
    };
    if matches!(scanner, StartScanner::None) {
        return None;
    }

    let match_pc = insts.len() - 1;
    let fast_match_pc = insts.get(match_pc).is_some_and(|i| i.op == Op::Match);

    let mut curr = [0_u64; 4];
    let mut starts_a = [u32::MAX; MAX_REGEX_STATES];
    let mut starts_b = [u32::MAX; MAX_REGEX_STATES];
    let mut curr_starts: &mut [u32; MAX_REGEX_STATES] = &mut starts_a;
    let mut next_starts: &mut [u32; MAX_REGEX_STATES] = &mut starts_b;
    let mut stack = [0_u8; MAX_REGEX_STATES];
    let mut best: Option<(usize, usize)> = None;
    let mut pos = core::cmp::min(initial_pos, haystack.len());

    while pos <= haystack.len() {
        let curr_empty = (curr[0] | curr[1] | curr[2] | curr[3]) == 0;
        if curr_empty {
            if best.is_some() || (start_anchored && pos > 0) {
                return best;
            }
            if !empty_match_possible && !start_anchored {
                pos = scanner.next_pos(haystack, pos, start_bytes);
                if pos >= haystack.len() {
                    return best;
                }
            }
        }

        // Only inject new start threads if we haven't already found an earlier start
        // and the current byte can actually begin a match.
        let allow_new_start = match best {
            Some((best_start, _)) => pos <= best_start,
            None => true,
        };
        let can_start_here = allow_new_start
            && (pos == 0 || !start_anchored)
            && (empty_match_possible
                || haystack
                    .get(pos)
                    .copied()
                    .is_some_and(|b| start_bytes.contains(b)));
        if can_start_here {
            add_epsilon_closure_with_start(
                insts,
                haystack,
                pos,
                0,
                pos as u32,
                &mut curr,
                curr_starts,
                &mut stack,
            );
        }

        if (curr[0] | curr[1] | curr[2] | curr[3]) == 0 {
            if best.is_some() || start_anchored {
                return best;
            }
            pos += 1;
            continue;
        }

        // Check active Match state(s).
        if fast_match_pc {
            if bit_is_set(&curr, match_pc) {
                let s = curr_starts.get(match_pc).copied().unwrap_or(0) as usize;
                match best {
                    None => best = Some((s, pos)),
                    Some((bs, be)) => {
                        if s < bs || (s == bs && pos > be) {
                            best = Some((s, pos));
                        }
                    }
                }
            }
        } else {
            for (word_idx, &word) in curr.iter().enumerate() {
                let mut w = word;
                while w != 0 {
                    let bit = w.trailing_zeros() as usize;
                    w &= w - 1;
                    let pc = (word_idx << 6) | bit;
                    if insts.get(pc).is_some_and(|i| i.op == Op::Match) {
                        let s = curr_starts.get(pc).copied().unwrap_or(0) as usize;
                        match best {
                            None => best = Some((s, pos)),
                            Some((bs, be)) => {
                                if s < bs || (s == bs && pos > be) {
                                    best = Some((s, pos));
                                }
                            }
                        }
                    }
                }
            }
        }

        if pos == haystack.len() {
            break;
        }

        let Some(&byte) = haystack.get(pos) else {
            break;
        };
        let mut next = [0_u64; 4];
        let mut any_next = false;
        for (word_idx, &word) in curr.iter().enumerate() {
            let mut w = word;
            while w != 0 {
                let bit = w.trailing_zeros() as usize;
                w &= w - 1;
                let pc = (word_idx << 6) | bit;
                let Some(&inst) = insts.get(pc) else {
                    continue;
                };
                let thread_start = curr_starts.get(pc).copied().unwrap_or(u32::MAX);
                if let Some((bs, _)) = best {
                    if (thread_start as usize) > bs {
                        continue;
                    }
                }
                if inst_matches_byte(inst, classes, byte) && pc + 1 < insts.len() {
                    add_epsilon_closure_with_start(
                        insts,
                        haystack,
                        pos + 1,
                        (pc + 1) as u8,
                        thread_start,
                        &mut next,
                        next_starts,
                        &mut stack,
                    );
                    any_next = true;
                }
            }
        }
        curr = next;
        if any_next {
            core::mem::swap(&mut curr_starts, &mut next_starts);
        } else if best.is_some() {
            return best;
        }
        pos += 1;
    }

    best
}

#[inline]
fn bit_is_set(set: &[u64; 4], pc: usize) -> bool {
    set.get(pc >> 6)
        .is_some_and(|w| ((w >> (pc & 63)) & 1) != 0)
}

#[inline]
fn bit_set(set: &mut [u64; 4], pc: usize) {
    if let Some(w) = set.get_mut(pc >> 6) {
        *w |= 1_u64 << (pc & 63);
    }
}

#[inline]
fn is_word_byte(b: u8) -> bool {
    b.is_ascii_alphanumeric() || b == b'_'
}

#[inline]
fn at_word_boundary(haystack: &[u8], pos: usize) -> bool {
    let left = pos > 0 && haystack.get(pos - 1).copied().is_some_and(is_word_byte);
    let right = haystack.get(pos).copied().is_some_and(is_word_byte);
    left != right
}

fn add_epsilon_closure(
    insts: &[Inst],
    haystack: &[u8],
    pos: usize,
    start_pc: u8,
    out: &mut [u64; 4],
    stack: &mut [u8; MAX_REGEX_STATES],
) {
    let start_idx = start_pc as usize;
    if start_idx >= insts.len() {
        return;
    }
    let mut visited = [0_u64; 4];
    bit_set(&mut visited, start_idx);
    stack[0] = start_pc;
    let mut sp = 1_usize;

    while sp > 0 {
        sp -= 1;
        let pc = stack.get(sp).copied().unwrap_or(0) as usize;
        let Some(&inst) = insts.get(pc) else {
            continue;
        };
        match inst.op {
            Op::Jump => {
                let target = inst.b as usize;
                if target < insts.len() && !bit_is_set(&visited, target) {
                    bit_set(&mut visited, target);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = target as u8;
                        sp += 1;
                    }
                }
            }
            Op::Split => {
                let t2 = inst.b as usize;
                let t1 = inst.a as usize;
                if t2 < insts.len() && !bit_is_set(&visited, t2) {
                    bit_set(&mut visited, t2);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = t2 as u8;
                        sp += 1;
                    }
                }
                if t1 < insts.len() && !bit_is_set(&visited, t1) {
                    bit_set(&mut visited, t1);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = t1 as u8;
                        sp += 1;
                    }
                }
            }
            Op::AnchorStart => {
                let next_pc = pc + 1;
                if pos == 0 && next_pc < insts.len() && !bit_is_set(&visited, next_pc) {
                    bit_set(&mut visited, next_pc);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = next_pc as u8;
                        sp += 1;
                    }
                }
            }
            Op::AnchorEnd => {
                let next_pc = pc + 1;
                if pos == haystack.len() && next_pc < insts.len() && !bit_is_set(&visited, next_pc)
                {
                    bit_set(&mut visited, next_pc);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = next_pc as u8;
                        sp += 1;
                    }
                }
            }
            Op::WordBoundary => {
                let next_pc = pc + 1;
                if at_word_boundary(haystack, pos)
                    && next_pc < insts.len()
                    && !bit_is_set(&visited, next_pc)
                {
                    bit_set(&mut visited, next_pc);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = next_pc as u8;
                        sp += 1;
                    }
                }
            }
            Op::NotWordBoundary => {
                let next_pc = pc + 1;
                if !at_word_boundary(haystack, pos)
                    && next_pc < insts.len()
                    && !bit_is_set(&visited, next_pc)
                {
                    bit_set(&mut visited, next_pc);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = next_pc as u8;
                        sp += 1;
                    }
                }
            }
            Op::Byte | Op::Any | Op::Class | Op::Match => {
                bit_set(out, pc);
            }
        }
    }
}

#[allow(clippy::too_many_arguments)]
fn add_epsilon_closure_with_start(
    insts: &[Inst],
    haystack: &[u8],
    pos: usize,
    start_pc: u8,
    thread_start: u32,
    out: &mut [u64; 4],
    out_starts: &mut [u32; MAX_REGEX_STATES],
    stack: &mut [u8; MAX_REGEX_STATES],
) {
    let start_idx = start_pc as usize;
    if start_idx >= insts.len() {
        return;
    }
    let mut visited = [0_u64; 4];
    bit_set(&mut visited, start_idx);
    stack[0] = start_pc;
    let mut sp = 1_usize;

    while sp > 0 {
        sp -= 1;
        let pc = stack.get(sp).copied().unwrap_or(0) as usize;
        let Some(&inst) = insts.get(pc) else {
            continue;
        };
        match inst.op {
            Op::Jump => {
                let target = inst.b as usize;
                if target < insts.len() && !bit_is_set(&visited, target) {
                    bit_set(&mut visited, target);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = target as u8;
                        sp += 1;
                    }
                }
            }
            Op::Split => {
                let t2 = inst.b as usize;
                let t1 = inst.a as usize;
                if t2 < insts.len() && !bit_is_set(&visited, t2) {
                    bit_set(&mut visited, t2);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = t2 as u8;
                        sp += 1;
                    }
                }
                if t1 < insts.len() && !bit_is_set(&visited, t1) {
                    bit_set(&mut visited, t1);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = t1 as u8;
                        sp += 1;
                    }
                }
            }
            Op::AnchorStart => {
                let next_pc = pc + 1;
                if pos == 0 && next_pc < insts.len() && !bit_is_set(&visited, next_pc) {
                    bit_set(&mut visited, next_pc);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = next_pc as u8;
                        sp += 1;
                    }
                }
            }
            Op::AnchorEnd => {
                let next_pc = pc + 1;
                if pos == haystack.len() && next_pc < insts.len() && !bit_is_set(&visited, next_pc)
                {
                    bit_set(&mut visited, next_pc);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = next_pc as u8;
                        sp += 1;
                    }
                }
            }
            Op::WordBoundary => {
                let next_pc = pc + 1;
                if at_word_boundary(haystack, pos)
                    && next_pc < insts.len()
                    && !bit_is_set(&visited, next_pc)
                {
                    bit_set(&mut visited, next_pc);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = next_pc as u8;
                        sp += 1;
                    }
                }
            }
            Op::NotWordBoundary => {
                let next_pc = pc + 1;
                if !at_word_boundary(haystack, pos)
                    && next_pc < insts.len()
                    && !bit_is_set(&visited, next_pc)
                {
                    bit_set(&mut visited, next_pc);
                    if let Some(slot) = stack.get_mut(sp) {
                        *slot = next_pc as u8;
                        sp += 1;
                    }
                }
            }
            Op::Byte | Op::Any | Op::Class | Op::Match => {
                if !bit_is_set(out, pc) {
                    bit_set(out, pc);
                    if let Some(slot) = out_starts.get_mut(pc) {
                        *slot = thread_start;
                    }
                } else if let Some(slot) = out_starts.get_mut(pc) {
                    if thread_start < *slot {
                        *slot = thread_start;
                    }
                }
            }
        }
    }
}

#[inline]
fn has_match_state(insts: &[Inst], set: &[u64; 4]) -> bool {
    for (word_idx, &word) in set.iter().enumerate() {
        let mut w = word;
        while w != 0 {
            let bit = w.trailing_zeros() as usize;
            w &= w - 1;
            let pc = (word_idx << 6) | bit;
            if insts.get(pc).is_some_and(|i| i.op == Op::Match) {
                return true;
            }
        }
    }
    false
}

#[inline]
fn inst_matches_byte(inst: Inst, classes: &[CharClass], byte: u8) -> bool {
    match inst.op {
        Op::Byte => {
            if inst.b == 1 {
                byte.to_ascii_lowercase() == inst.a
            } else {
                byte == inst.a
            }
        }
        Op::Any => byte != b'\n',
        Op::Class => classes
            .get(inst.a as usize)
            .is_some_and(|c| c.contains(byte)),
        _ => false,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn basic_operators_quantifiers_and_classes() {
        let re = Regex::compile(br"(?i)^/api/v[0-9]+/(?:users|items)/\d{2,4}$").unwrap();
        assert!(re.is_match(b"/API/v2/Users/123"));
        assert!(re.is_match(b"/api/v10/items/9999"));
        assert!(!re.is_match(b"/api/v2/users/1"));
        assert!(!re.is_match(b"/api/v2/users/12345"));
        assert!(!re.is_match(b"/x/api/v2/users/123"));

        let re2 = Regex::compile(br"\bunion\s+(?:all\s+)?select\b").unwrap();
        assert!(re2.is_match(b"1 union   all select 2"));
        assert_eq!(re2.find_first(b"xx union select yy"), Some((3, 15)));
        assert!(!re2.is_match(b"reunion selection"));
    }

    #[test]
    fn negated_class_and_escapes() {
        let re = Regex::compile(br"[^a-z0-9_]+\x2f\t").unwrap();
        assert!(re.is_match(b"!!!/\t"));
        assert!(!re.is_match(b"abc/\t"));
    }

    #[test]
    fn rejects_nonlinear_and_malformed_patterns() {
        assert_eq!(
            Regex::compile(br"(a)\1").unwrap_err(),
            RegexError::UnsupportedBackreference
        );
        assert_eq!(
            Regex::compile(br"foo(?=bar)").unwrap_err(),
            RegexError::UnsupportedLookaround
        );
        assert_eq!(
            Regex::compile(br"foo(?!bar)").unwrap_err(),
            RegexError::UnsupportedLookaround
        );
        assert_eq!(
            Regex::compile(br"(?<=foo)bar").unwrap_err(),
            RegexError::UnsupportedLookaround
        );
        assert_eq!(
            Regex::compile(br"(?<!foo)bar").unwrap_err(),
            RegexError::UnsupportedLookaround
        );
        assert!(Regex::compile(br"(abc").is_err());
        assert!(Regex::compile(br"abc)").is_err());
        assert!(Regex::compile(br"[abc").is_err());
        assert!(Regex::compile(br"a{65}").is_err());
        assert!(Regex::compile(br"a{5,3}").is_err());
        assert!(Regex::compile(&[b'a'; 513]).is_err());
        assert!(Regex::compile(br"(a{20}){20}").is_err());
    }

    #[test]
    fn linear_time_redos_immunity() {
        let re = Regex::compile(br"(a+)+$").unwrap();
        let mut evil = [b'a'; 4097];
        evil[4096] = b'b';
        assert!(!re.is_match(&evil));
        assert!(re.is_match(&evil[..4096]));
    }

    #[test]
    fn case_insensitive_flag_persists_across_alternation_and_scopes_to_group() {
        let re = Regex::compile(br"(?i)foo|bar").unwrap();
        assert!(re.is_match(b"FOO"));
        assert!(re.is_match(b"BAR"));
        assert!(re.is_match(b"bAr"));

        let scoped = Regex::compile(br"(?:(?i)foo|bar)baz").unwrap();
        assert!(scoped.is_match(b"BARbaz"));
        assert!(!scoped.is_match(b"BARBAZ"));
    }

    #[test]
    fn scanners_find_first_byte_in_unaligned_blocks_and_tails() {
        for needle in 0..=u8::MAX {
            let alternate = needle.wrapping_add(3);
            let mut data = [needle ^ 1; 104];
            for i in 0..100 {
                data[i] = if i % 2 == 0 { needle } else { alternate };
                data[i + 1] = needle;
                for start in 0..=i.min(7) {
                    let bytes = &data[start..];
                    let want = bytes.iter().position(|&b| b == needle);
                    assert_eq!(find_byte_swar(bytes, needle), want);
                    assert_eq!(find_byte2_swar(bytes, needle, alternate), Some(i - start));
                    assert_eq!(find_byte2_swar(&data[start..i], needle, alternate), None);
                }
                data[i] = needle ^ 1;
                data[i + 1] = needle ^ 1;
            }
        }
    }

    #[test]
    fn bitmap_scan_matches_linear_search_at_every_offset() {
        let mut cls = CharClass::EMPTY;
        for b in [0, 17, b'D', b'k', b'~', 255] {
            cls.set(b);
        }
        let scanner = StartScanner::from_class(&cls);
        let mut bytes = [b'a'; 128];
        for hit in 0..bytes.len() {
            bytes[hit] = b'k';
            for from in 0..=bytes.len() {
                let want = if hit >= from { hit } else { bytes.len() };
                assert_eq!(scanner.next_pos(&bytes, from, &cls), want);
            }
            bytes[hit] = b'a';
        }
    }

    #[test]
    fn start_bytes_and_swar_scanners_preserve_exact_semantics() {
        // Empty-matchable regex must never skip empty matches.
        let opt = Regex::compile(br"a*").unwrap();
        assert!(opt.empty_match_possible());
        assert_eq!(opt.find_first(b""), Some((0, 0)));
        assert_eq!(opt.find_first(b"bbb"), Some((0, 0)));
        assert_eq!(opt.find_first(b"aaab"), Some((0, 3)));

        // Single-byte start scanner (`;`).
        let single = Regex::compile(br";\s*drop\s+table").unwrap();
        assert!(!single.empty_match_possible());
        assert!(single.start_bytes().contains(b';'));
        assert!(!single.start_bytes().contains(b'a'));
        let mut hay = vec![b'x'; 60_000];
        hay.extend_from_slice(b"; drop table users");
        assert_eq!(single.find_first(&hay), Some((60_000, 60_012)));

        // Pair start scanner (`s`/`S` for `(?i)\bselect\s+\w+\s+from\b`) + `initial_pos` hint.
        let pair = Regex::compile(br"(?i)\bselect\s+[a-z0-9_]+\s+from\b").unwrap();
        assert!(pair.start_bytes().contains(b's'));
        assert!(pair.start_bytes().contains(b'S'));
        assert!(!pair.start_bytes().contains(b'x'));
        let sample = b"abcselect x from y; SELECT id FROM users";
        assert_eq!(pair.find_first(sample), Some((20, 34)));
        // With `initial_pos` at the first `"select"` (offset 3), word boundary must reject offset 3
        // and still find the real match at offset 20.
        assert_eq!(
            eval_find_first_with_start(
                pair.insts(),
                pair.classes(),
                pair.is_start_anchored(),
                &pair.start_bytes(),
                pair.empty_match_possible(),
                sample,
                3,
            ),
            Some((20, 34))
        );

        // Start-anchored regex with non-zero initial_pos must return None.
        let anchored = Regex::compile(br"^/admin").unwrap();
        assert_eq!(anchored.find_first(b"/admin/ok"), Some((0, 6)));
        assert_eq!(
            eval_find_first_with_start(
                anchored.insts(),
                anchored.classes(),
                anchored.is_start_anchored(),
                &anchored.start_bytes(),
                anchored.empty_match_possible(),
                b"/admin/ok",
                1,
            ),
            None
        );
    }
}
