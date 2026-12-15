use crate::{BucketSpec, ConfigError};

pub const MIN_MAX_KEYS: u32 = 1;
pub const MAX_MAX_KEYS: u32 = 65_536;
pub const DEFAULT_MAX_KEYS: u32 = 4_096;

pub const MAX_EMISSION_INTERVAL_NS: u64 = 3_600_000_000_000;
pub const MAX_BURST: u32 = 1_000_000;

pub const DEFAULT_HTTP_SOURCE_SPEC: BucketSpec = BucketSpec {
    emission_interval_ns: 100_000_000,
    burst: 20,
};
pub const DEFAULT_HTTP_GLOBAL_SPEC: BucketSpec = BucketSpec {
    emission_interval_ns: 10_000_000,
    burst: 200,
};
pub const DEFAULT_L4_SOURCE_SPEC: BucketSpec = BucketSpec {
    emission_interval_ns: 200_000_000,
    burst: 10,
};

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum ConfigDecodeError {
    InvalidJson,
    UnknownField,
    DuplicateField,
    MissingField,
    InvalidValue,
    Bucket(ConfigError),
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct GlobalBucketConfig {
    pub enabled: bool,
    pub spec: BucketSpec,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct HttpRateConfig {
    pub source: BucketSpec,
    pub global: GlobalBucketConfig,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct L4RateConfig {
    pub source: BucketSpec,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct RateLimitConfig {
    pub enabled: bool,
    pub max_keys: u32,
    pub http: HttpRateConfig,
    pub l4: L4RateConfig,
}

impl Default for RateLimitConfig {
    fn default() -> Self {
        Self {
            enabled: true,
            max_keys: DEFAULT_MAX_KEYS,
            http: HttpRateConfig {
                source: DEFAULT_HTTP_SOURCE_SPEC,
                global: GlobalBucketConfig {
                    enabled: false,
                    spec: DEFAULT_HTTP_GLOBAL_SPEC,
                },
            },
            l4: L4RateConfig {
                source: DEFAULT_L4_SOURCE_SPEC,
            },
        }
    }
}

impl RateLimitConfig {
    pub fn parse(input: &[u8]) -> Result<Self, ConfigDecodeError> {
        let mut cursor = JsonCursor::new(input);
        cursor.skip_ws();
        if cursor.is_eof() {
            return Ok(Self::default());
        }
        let mut config = Self::default();
        let mut seen_enabled = false;
        let mut seen_max_keys = false;
        let mut seen_http = false;
        let mut seen_l4 = false;

        cursor.expect_object(|key, cursor| match key {
            "enabled" => {
                mark_once(&mut seen_enabled)?;
                config.enabled = cursor.parse_bool()?;
                Ok(())
            }
            "max_keys" => {
                mark_once(&mut seen_max_keys)?;
                let value = cursor.parse_u64()?;
                if !(MIN_MAX_KEYS as u64..=MAX_MAX_KEYS as u64).contains(&value) {
                    return Err(ConfigDecodeError::InvalidValue);
                }
                config.max_keys = value as u32;
                Ok(())
            }
            "http" => {
                mark_once(&mut seen_http)?;
                config.http = parse_http_config(cursor)?;
                Ok(())
            }
            "l4" => {
                mark_once(&mut seen_l4)?;
                config.l4 = parse_l4_config(cursor)?;
                Ok(())
            }
            _ => Err(ConfigDecodeError::UnknownField),
        })?;
        cursor.skip_ws();
        if !cursor.is_eof() {
            return Err(ConfigDecodeError::InvalidJson);
        }
        config.validate()?;
        Ok(config)
    }

    pub fn validate(&self) -> Result<(), ConfigDecodeError> {
        if !(MIN_MAX_KEYS..=MAX_MAX_KEYS).contains(&self.max_keys) {
            return Err(ConfigDecodeError::InvalidValue);
        }
        validate_bucket(self.http.source)?;
        validate_bucket(self.http.global.spec)?;
        validate_bucket(self.l4.source)?;
        Ok(())
    }
}

fn validate_bucket(spec: BucketSpec) -> Result<(), ConfigDecodeError> {
    if spec.emission_interval_ns == 0 || spec.emission_interval_ns > MAX_EMISSION_INTERVAL_NS {
        return Err(ConfigDecodeError::InvalidValue);
    }
    if spec.burst == 0 || spec.burst > MAX_BURST {
        return Err(ConfigDecodeError::InvalidValue);
    }
    spec.validate().map_err(ConfigDecodeError::Bucket)?;
    Ok(())
}

fn parse_http_config(cursor: &mut JsonCursor<'_>) -> Result<HttpRateConfig, ConfigDecodeError> {
    let mut source = None;
    let mut global = None;
    cursor.expect_object(|key, cursor| match key {
        "source" => {
            if source.is_some() {
                return Err(ConfigDecodeError::DuplicateField);
            }
            source = Some(parse_bucket_spec(cursor)?);
            Ok(())
        }
        "global" => {
            if global.is_some() {
                return Err(ConfigDecodeError::DuplicateField);
            }
            global = Some(parse_global_bucket(cursor)?);
            Ok(())
        }
        _ => Err(ConfigDecodeError::UnknownField),
    })?;
    Ok(HttpRateConfig {
        source: source.ok_or(ConfigDecodeError::MissingField)?,
        global: global.ok_or(ConfigDecodeError::MissingField)?,
    })
}

fn parse_l4_config(cursor: &mut JsonCursor<'_>) -> Result<L4RateConfig, ConfigDecodeError> {
    let mut source = None;
    cursor.expect_object(|key, cursor| match key {
        "source" => {
            if source.is_some() {
                return Err(ConfigDecodeError::DuplicateField);
            }
            source = Some(parse_bucket_spec(cursor)?);
            Ok(())
        }
        _ => Err(ConfigDecodeError::UnknownField),
    })?;
    Ok(L4RateConfig {
        source: source.ok_or(ConfigDecodeError::MissingField)?,
    })
}

fn parse_bucket_spec(cursor: &mut JsonCursor<'_>) -> Result<BucketSpec, ConfigDecodeError> {
    let mut interval = None;
    let mut burst = None;
    cursor.expect_object(|key, cursor| match key {
        "emission_interval_ns" => {
            if interval.is_some() {
                return Err(ConfigDecodeError::DuplicateField);
            }
            interval = Some(cursor.parse_u64()?);
            Ok(())
        }
        "burst" => {
            if burst.is_some() {
                return Err(ConfigDecodeError::DuplicateField);
            }
            let value = cursor.parse_u64()?;
            let burst_val = u32::try_from(value).map_err(|_| ConfigDecodeError::InvalidValue)?;
            burst = Some(burst_val);
            Ok(())
        }
        _ => Err(ConfigDecodeError::UnknownField),
    })?;
    let spec = BucketSpec {
        emission_interval_ns: interval.ok_or(ConfigDecodeError::MissingField)?,
        burst: burst.ok_or(ConfigDecodeError::MissingField)?,
    };
    validate_bucket(spec)?;
    Ok(spec)
}

fn parse_global_bucket(
    cursor: &mut JsonCursor<'_>,
) -> Result<GlobalBucketConfig, ConfigDecodeError> {
    let mut enabled = None;
    let mut interval = None;
    let mut burst = None;
    cursor.expect_object(|key, cursor| match key {
        "enabled" => {
            if enabled.is_some() {
                return Err(ConfigDecodeError::DuplicateField);
            }
            enabled = Some(cursor.parse_bool()?);
            Ok(())
        }
        "emission_interval_ns" => {
            if interval.is_some() {
                return Err(ConfigDecodeError::DuplicateField);
            }
            interval = Some(cursor.parse_u64()?);
            Ok(())
        }
        "burst" => {
            if burst.is_some() {
                return Err(ConfigDecodeError::DuplicateField);
            }
            let value = cursor.parse_u64()?;
            let burst_val = u32::try_from(value).map_err(|_| ConfigDecodeError::InvalidValue)?;
            burst = Some(burst_val);
            Ok(())
        }
        _ => Err(ConfigDecodeError::UnknownField),
    })?;
    let spec = BucketSpec {
        emission_interval_ns: interval.ok_or(ConfigDecodeError::MissingField)?,
        burst: burst.ok_or(ConfigDecodeError::MissingField)?,
    };
    validate_bucket(spec)?;
    Ok(GlobalBucketConfig {
        enabled: enabled.ok_or(ConfigDecodeError::MissingField)?,
        spec,
    })
}

fn mark_once(slot: &mut bool) -> Result<(), ConfigDecodeError> {
    if *slot {
        return Err(ConfigDecodeError::DuplicateField);
    }
    *slot = true;
    Ok(())
}

struct JsonCursor<'a> {
    bytes: &'a [u8],
    offset: usize,
}

impl<'a> JsonCursor<'a> {
    const fn new(bytes: &'a [u8]) -> Self {
        Self { bytes, offset: 0 }
    }

    fn is_eof(&self) -> bool {
        self.offset >= self.bytes.len()
    }

    fn peek(&self) -> Option<u8> {
        self.bytes.get(self.offset).copied()
    }

    fn next(&mut self) -> Option<u8> {
        let byte = self.peek()?;
        self.offset += 1;
        Some(byte)
    }

    fn skip_ws(&mut self) {
        while matches!(self.peek(), Some(b' ' | b'\t' | b'\r' | b'\n')) {
            self.offset += 1;
        }
    }

    fn expect_byte(&mut self, expected: u8) -> Result<(), ConfigDecodeError> {
        self.skip_ws();
        match self.next() {
            Some(byte) if byte == expected => Ok(()),
            _ => Err(ConfigDecodeError::InvalidJson),
        }
    }

    fn expect_object<F>(&mut self, mut on_field: F) -> Result<(), ConfigDecodeError>
    where
        F: FnMut(&str, &mut Self) -> Result<(), ConfigDecodeError>,
    {
        self.expect_byte(b'{')?;
        self.skip_ws();
        if self.peek() == Some(b'}') {
            self.offset += 1;
            return Ok(());
        }
        loop {
            let key = self.parse_simple_string()?;
            self.expect_byte(b':')?;
            self.skip_ws();
            on_field(key, self)?;
            self.skip_ws();
            match self.next() {
                Some(b',') => continue,
                Some(b'}') => return Ok(()),
                _ => return Err(ConfigDecodeError::InvalidJson),
            }
        }
    }

    fn parse_simple_string(&mut self) -> Result<&'a str, ConfigDecodeError> {
        self.skip_ws();
        if self.next() != Some(b'"') {
            return Err(ConfigDecodeError::InvalidJson);
        }
        let start = self.offset;
        while let Some(byte) = self.next() {
            if byte == b'"' {
                let raw = self
                    .bytes
                    .get(start..self.offset - 1)
                    .ok_or(ConfigDecodeError::InvalidJson)?;
                return core::str::from_utf8(raw).map_err(|_| ConfigDecodeError::InvalidJson);
            }
            if byte == b'\\' || byte < 0x20 {
                return Err(ConfigDecodeError::InvalidJson);
            }
        }
        Err(ConfigDecodeError::InvalidJson)
    }

    fn parse_bool(&mut self) -> Result<bool, ConfigDecodeError> {
        self.skip_ws();
        if self.consume_literal(b"true") {
            Ok(true)
        } else if self.consume_literal(b"false") {
            Ok(false)
        } else {
            Err(ConfigDecodeError::InvalidValue)
        }
    }

    fn parse_u64(&mut self) -> Result<u64, ConfigDecodeError> {
        self.skip_ws();
        let start = self.offset;
        let Some(first) = self.peek() else {
            return Err(ConfigDecodeError::InvalidJson);
        };
        if !first.is_ascii_digit() {
            return Err(ConfigDecodeError::InvalidValue);
        }
        if first == b'0' {
            self.offset += 1;
            if self.peek().is_some_and(|b| b.is_ascii_digit()) {
                return Err(ConfigDecodeError::InvalidJson);
            }
            if matches!(self.peek(), Some(b'.' | b'e' | b'E')) {
                return Err(ConfigDecodeError::InvalidValue);
            }
            return Ok(0);
        }
        let mut value: u64 = 0;
        while let Some(byte) = self.peek() {
            if !byte.is_ascii_digit() {
                break;
            }
            self.offset += 1;
            value = value
                .checked_mul(10)
                .and_then(|v| v.checked_add(byte.wrapping_sub(b'0') as u64))
                .ok_or(ConfigDecodeError::InvalidValue)?;
        }
        if self.offset == start || matches!(self.peek(), Some(b'.' | b'e' | b'E')) {
            return Err(ConfigDecodeError::InvalidValue);
        }
        Ok(value)
    }

    fn consume_literal(&mut self, literal: &[u8]) -> bool {
        if let Some(end) = self.offset.checked_add(literal.len())
            && self
                .bytes
                .get(self.offset..end)
                .is_some_and(|slice| slice == literal)
        {
            self.offset = end;
            true
        } else {
            false
        }
    }
}
