#![cfg_attr(target_arch = "wasm32", no_std)]
#![forbid(unsafe_op_in_unsafe_fn)]

//! Bounded, node-local GCRA admission logic.
//!
//! Time and atomic mutation are provided via canonical `nre:policy/v1` host
//! capabilities (`nre_host_monotonic_now` and `nre_host_state_cas`).

mod config;
mod gcra;
mod limiter;
mod runtime;

#[cfg(target_arch = "wasm32")]
mod wasm;

pub use config::{
    ConfigDecodeError, GlobalBucketConfig, HttpRateConfig, L4RateConfig, RateLimitConfig,
};
pub use gcra::{BucketSpec, ConfigError, GcraState, Preview};
pub use limiter::{
    Admission, AdmissionKind, CounterKey, DecisionReason, LocalLimiter, MonotonicInstant, StableId,
};
pub use runtime::{RateLimitRuntime, RuntimeEvalError, RuntimeEvaluation};
