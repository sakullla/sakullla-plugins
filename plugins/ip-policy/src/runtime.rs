use nre_policy_guest::{
    AbiStatus, DatasetClassification as WireClassification, DatasetClassificationKind,
    DatasetMatchCoverage, DatasetQueryRequest, DatasetQueryStatus, DatasetReference,
    DatasetResolveRequest, GuestError, HostClient, HostLimits, HostTransport, InitRequest,
    PolicyAction, PolicyDomainSource, PolicySecurityEvent, ReasonCode, RuntimeErrorCode,
    SecurityEventAction, SecurityEventCode, SecurityEventReason,
};

use crate::config::{
    Config, FixedStr, MAX_CLASSIFICATIONS, MAX_DATASETS, MAX_RULES, OverlayScratch, Rule, Selector,
};
use crate::trie::{ipv4_mask, ipv6_mask};
use crate::{IpAddress, RuleEffect};

pub(crate) const HOST_REQUEST_BYTES: usize = 16384;
pub(crate) const HOST_RESPONSE_BYTES: usize = 4096;

const DATASET_CALL_MICROS: u32 = 12000;
const DATASET_RESPONSE_BYTES: u32 = 4096;
const HOST_CALLS: u16 = 8;

#[cfg(any(target_arch = "wasm32", test))]
pub(crate) const fn init_lifecycle_status(initialized: bool) -> AbiStatus {
    if initialized {
        AbiStatus::InvalidArgument
    } else {
        AbiStatus::Ok
    }
}

#[cfg(any(target_arch = "wasm32", test))]
pub(crate) const fn reset_lifecycle_status(input_active: bool, output_active: bool) -> AbiStatus {
    if input_active || output_active {
        AbiStatus::InvalidArgument
    } else {
        AbiStatus::Ok
    }
}

#[cfg(any(target_arch = "wasm32", test))]
pub(crate) const fn valid_input_allocation(size: u32, maximum: usize) -> bool {
    size != 0 && size as usize <= maximum
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct OwnedReference {
    handle: FixedStr<256>,
    instance_id: FixedStr<512>,
    generation: FixedStr<512>,
    source_id: FixedStr<32>,
    version_digest: FixedStr<71>,
}

pub fn emit_failure<H: HostTransport>(error: EvaluationError, transport: H) {
    if let Ok(mut host) = HostClient::<_, 64, 1>::new(transport, HostLimits::new(1, 1)) {
        let _ = host.emit_policy_event(error.event);
    }
}

#[cfg(any(target_arch = "wasm32", test))]
pub(crate) fn emit_failure_with_host<H: HostTransport>(
    error: EvaluationError,
    host: &mut HostClient<H, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>,
) {
    if host.reset_limits(HostLimits::new(1, 1)).is_ok() {
        let _ = host.emit_policy_event(error.event);
    }
}

impl OwnedReference {
    const EMPTY: Self = Self {
        handle: FixedStr::EMPTY,
        instance_id: FixedStr::EMPTY,
        generation: FixedStr::EMPTY,
        source_id: FixedStr::EMPTY,
        version_digest: FixedStr::EMPTY,
    };

    fn copy_from(reference: DatasetReference<'_>) -> Result<Self, RuntimeErrorCode> {
        let mut result = Self::EMPTY;
        result
            .handle
            .set(reference.handle)
            .map_err(|_| RuntimeErrorCode::InvalidArgument)?;
        result
            .instance_id
            .set(reference.instance_id)
            .map_err(|_| RuntimeErrorCode::InvalidArgument)?;
        result
            .generation
            .set(reference.generation)
            .map_err(|_| RuntimeErrorCode::InvalidArgument)?;
        result
            .source_id
            .set(reference.source_id)
            .map_err(|_| RuntimeErrorCode::InvalidArgument)?;
        result
            .version_digest
            .set(reference.version_digest)
            .map_err(|_| RuntimeErrorCode::InvalidArgument)?;
        Ok(result)
    }

    fn borrowed(&self) -> DatasetReference<'_> {
        DatasetReference {
            handle: self.handle.as_str(),
            instance_id: self.instance_id.as_str(),
            generation: self.generation.as_str(),
            source_id: self.source_id.as_str(),
            version_digest: self.version_digest.as_str(),
        }
    }
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
struct V4Rule {
    network: u32,
    mask: u32,
    rule_index: u16,
}

impl V4Rule {
    const EMPTY: Self = Self {
        network: 0,
        mask: 0,
        rule_index: 0,
    };
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
struct V6Rule {
    network: u128,
    mask: u128,
    rule_index: u16,
}

impl V6Rule {
    const EMPTY: Self = Self {
        network: 0,
        mask: 0,
        rule_index: 0,
    };
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
struct ClassRule {
    classification: u8,
    rule_index: u16,
}

impl ClassRule {
    const EMPTY: Self = Self {
        classification: 0,
        rule_index: 0,
    };
}

#[derive(Clone, Debug, Eq, PartialEq)]
struct PrecomputedIndex {
    // Partitioned: [0..v4_deny_len] = Deny, [v4_deny_len..v4_deny_len + v4_allow_len] = Allow.
    v4_rules: [V4Rule; MAX_RULES],
    v4_deny_len: u16,
    v4_allow_len: u16,
    // Partitioned: [0..v6_deny_len] = Deny, [v6_deny_len..v6_deny_len + v6_allow_len] = Allow.
    v6_rules: [V6Rule; MAX_RULES],
    v6_deny_len: u16,
    v6_allow_len: u16,
    // Partitioned: [0..class_deny_len] = Deny, [class_deny_len..class_deny_len + class_allow_len] = Allow.
    class_rules: [ClassRule; MAX_RULES],
    class_deny_len: u16,
    class_allow_len: u16,
    // Static per-dataset classification bitmasks required by global province_whitelist and rules.
    global_dataset_mask: [u64; MAX_DATASETS],
    has_datasets: bool,
    has_global_dataset_queries: bool,
    has_province_whitelist: bool,
}

impl PrecomputedIndex {
    const EMPTY: Self = Self {
        v4_rules: [V4Rule::EMPTY; MAX_RULES],
        v4_deny_len: 0,
        v4_allow_len: 0,
        v6_rules: [V6Rule::EMPTY; MAX_RULES],
        v6_deny_len: 0,
        v6_allow_len: 0,
        class_rules: [ClassRule::EMPTY; MAX_RULES],
        class_deny_len: 0,
        class_allow_len: 0,
        global_dataset_mask: [0; MAX_DATASETS],
        has_datasets: false,
        has_global_dataset_queries: false,
        has_province_whitelist: false,
    };

    fn build(config: &Config) -> Result<Self, RuntimeErrorCode> {
        let mut index = Self::EMPTY;
        index.has_datasets = config.dataset_len != 0;
        index.has_province_whitelist = config.province_len != 0;

        for &raw_idx in config
            .province_whitelist
            .get(..config.province_len as usize)
            .unwrap_or(&[])
        {
            let classification = config
                .classifications
                .get(raw_idx as usize)
                .ok_or(RuntimeErrorCode::InvalidArgument)?;
            let slot = index
                .global_dataset_mask
                .get_mut(classification.dataset as usize)
                .ok_or(RuntimeErrorCode::InvalidArgument)?;
            *slot |= 1u64 << classification.index_in_dataset;
        }

        let mut v4_len = 0usize;
        let mut v6_len = 0usize;
        let mut class_len = 0usize;

        for effect in [RuleEffect::Deny, RuleEffect::Allow] {
            let v4_start = v4_len;
            let v6_start = v6_len;
            let class_start = class_len;

            for (pos, rule) in config.rules().iter().copied().enumerate() {
                if rule.action != effect {
                    continue;
                }
                let rule_index = (pos + 1) as u16;
                match rule.selector {
                    Selector::Ip(address) => {
                        if address.is_ipv4() {
                            *index
                                .v4_rules
                                .get_mut(v4_len)
                                .ok_or(RuntimeErrorCode::InvalidArgument)? = V4Rule {
                                network: address.ipv4_u32(),
                                mask: u32::MAX,
                                rule_index,
                            };
                            v4_len += 1;
                        } else {
                            *index
                                .v6_rules
                                .get_mut(v6_len)
                                .ok_or(RuntimeErrorCode::InvalidArgument)? = V6Rule {
                                network: address.ipv6_u128(),
                                mask: u128::MAX,
                                rule_index,
                            };
                            v6_len += 1;
                        }
                    }
                    Selector::Cidr(cidr) => {
                        let network = cidr.network();
                        if network.is_ipv4() {
                            *index
                                .v4_rules
                                .get_mut(v4_len)
                                .ok_or(RuntimeErrorCode::InvalidArgument)? = V4Rule {
                                network: network.ipv4_u32(),
                                mask: ipv4_mask(cidr.prefix_bits()),
                                rule_index,
                            };
                            v4_len += 1;
                        } else {
                            *index
                                .v6_rules
                                .get_mut(v6_len)
                                .ok_or(RuntimeErrorCode::InvalidArgument)? = V6Rule {
                                network: network.ipv6_u128(),
                                mask: ipv6_mask(cidr.prefix_bits()),
                                rule_index,
                            };
                            v6_len += 1;
                        }
                    }
                    Selector::Classification(cls_idx) => {
                        let classification = config
                            .classifications
                            .get(cls_idx as usize)
                            .ok_or(RuntimeErrorCode::InvalidArgument)?;
                        let slot = index
                            .global_dataset_mask
                            .get_mut(classification.dataset as usize)
                            .ok_or(RuntimeErrorCode::InvalidArgument)?;
                        *slot |= 1u64 << classification.index_in_dataset;
                        *index
                            .class_rules
                            .get_mut(class_len)
                            .ok_or(RuntimeErrorCode::InvalidArgument)? = ClassRule {
                            classification: cls_idx,
                            rule_index,
                        };
                        class_len += 1;
                    }
                }
            }

            match effect {
                RuleEffect::Deny => {
                    index.v4_deny_len = (v4_len - v4_start) as u16;
                    index.v6_deny_len = (v6_len - v6_start) as u16;
                    index.class_deny_len = (class_len - class_start) as u16;
                }
                RuleEffect::Allow => {
                    index.v4_allow_len = (v4_len - v4_start) as u16;
                    index.v6_allow_len = (v6_len - v6_start) as u16;
                    index.class_allow_len = (class_len - class_start) as u16;
                }
            }
        }

        index.has_global_dataset_queries = index.global_dataset_mask.iter().any(|&mask| mask != 0);
        Ok(index)
    }

    #[inline]
    fn v4_slice(&self, effect: RuleEffect) -> &[V4Rule] {
        let deny = self.v4_deny_len as usize;
        match effect {
            RuleEffect::Deny => self.v4_rules.get(..deny).unwrap_or(&[]),
            RuleEffect::Allow => self
                .v4_rules
                .get(deny..deny + self.v4_allow_len as usize)
                .unwrap_or(&[]),
        }
    }

    #[inline]
    fn v6_slice(&self, effect: RuleEffect) -> &[V6Rule] {
        let deny = self.v6_deny_len as usize;
        match effect {
            RuleEffect::Deny => self.v6_rules.get(..deny).unwrap_or(&[]),
            RuleEffect::Allow => self
                .v6_rules
                .get(deny..deny + self.v6_allow_len as usize)
                .unwrap_or(&[]),
        }
    }

    #[inline]
    fn class_deny(&self) -> &[ClassRule] {
        self.class_rules
            .get(..self.class_deny_len as usize)
            .unwrap_or(&[])
    }

    #[inline]
    fn class_allow(&self) -> &[ClassRule] {
        let deny = self.class_deny_len as usize;
        self.class_rules
            .get(deny..deny + self.class_allow_len as usize)
            .unwrap_or(&[])
    }
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct RuntimeState {
    pub config: Config,
    generation: FixedStr<512>,
    references: [OwnedReference; MAX_DATASETS],
    index: PrecomputedIndex,
}

impl RuntimeState {
    pub fn initialize<H: HostTransport>(
        request: InitRequest<'_>,
        transport: H,
    ) -> Result<Self, RuntimeErrorCode> {
        let mut host =
            HostClient::<H, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>::new_zeroed(transport);
        Self::initialize_with_host(request, &mut host)
    }

    pub(crate) fn initialize_with_host<H: HostTransport>(
        request: InitRequest<'_>,
        host: &mut HostClient<H, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>,
    ) -> Result<Self, RuntimeErrorCode> {
        if request.generation.is_empty()
            || !request
                .granted_scopes
                .contains("dataset.resolve")
                .map_err(map_guest)?
            || !request
                .granted_scopes
                .contains("dataset.query")
                .map_err(map_guest)?
            || !request
                .granted_scopes
                .contains("policy.trusted-source")
                .map_err(map_guest)?
        {
            return Err(RuntimeErrorCode::PermissionDenied);
        }
        let config =
            Config::parse(request.config).map_err(|_| RuntimeErrorCode::InvalidArgument)?;
        let index = PrecomputedIndex::build(&config)?;
        let mut generation = FixedStr::EMPTY;
        generation
            .set(request.generation)
            .map_err(|_| RuntimeErrorCode::InvalidArgument)?;
        let mut references = [OwnedReference::EMPTY; MAX_DATASETS];
        host.reset_limits(HostLimits::new(HOST_CALLS, DATASET_RESPONSE_BYTES as usize))
            .map_err(map_guest)?;
        for dataset_index in 0..config.dataset_len as usize {
            let source_id = config
                .datasets
                .get(dataset_index)
                .ok_or(RuntimeErrorCode::InvalidArgument)?
                .source_id
                .as_str();
            let response = host
                .dataset_resolve(DatasetResolveRequest {
                    source_id,
                    max_duration_micros: DATASET_CALL_MICROS,
                    max_response_bytes: DATASET_RESPONSE_BYTES,
                })
                .map_err(map_guest)?;
            let reference = response
                .reference
                .ok_or_else(|| map_runtime_failure(response.error.unwrap().code))?;
            if reference.source_id != source_id || reference.generation != request.generation {
                return Err(RuntimeErrorCode::PermissionDenied);
            }
            if dataset_index != 0
                && references.first().is_some_and(|first| {
                    reference.instance_id != first.instance_id.as_str()
                        || reference.generation != first.generation.as_str()
                })
            {
                return Err(RuntimeErrorCode::PermissionDenied);
            }
            *references
                .get_mut(dataset_index)
                .ok_or(RuntimeErrorCode::InvalidArgument)? = OwnedReference::copy_from(reference)?;
        }
        Ok(Self {
            config,
            generation,
            references,
            index,
        })
    }

    pub fn evaluate<H: HostTransport>(
        &self,
        overlay_payload: &[u8],
        transport: H,
    ) -> Result<Evaluation, EvaluationError> {
        let mut host =
            HostClient::<H, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>::new_zeroed(transport);
        let mut scratch = OverlayScratch::EMPTY;
        self.evaluate_with_scratch(overlay_payload, &mut host, &mut scratch)
    }

    pub(crate) fn evaluate_with_scratch<H: HostTransport>(
        &self,
        overlay_payload: &[u8],
        host: &mut HostClient<H, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>,
        overlay_scratch: &mut OverlayScratch,
    ) -> Result<Evaluation, EvaluationError> {
        let overlay = if overlay_payload.is_empty() {
            None
        } else {
            Some(
                overlay_scratch
                    .parse(overlay_payload, &self.config)
                    .map_err(|_| EvaluationError::data_invalid())?,
            )
        };
        host.reset_limits(HostLimits::new(HOST_CALLS, DATASET_RESPONSE_BYTES as usize))
            .map_err(EvaluationError::host)?;

        let trusted = host.read_trusted_source().map_err(EvaluationError::host)?;
        let source = match trusted.source {
            Some(source) => source,
            None => {
                return Err(EvaluationError::source_failure(trusted.error.unwrap().code));
            }
        };
        if source.generation != self.generation.as_str()
            || (self.index.has_datasets
                && self
                    .references
                    .first()
                    .is_some_and(|reference| source.instance_id != reference.instance_id.as_str()))
        {
            return Err(EvaluationError::source_unauthenticated());
        }
        let address = IpAddress::from_network_bytes(source.source_address)
            .map_err(|_| EvaluationError::source_unauthenticated())?;

        // Step 1: Local Deny (global then overlay) precedes any dataset queries.
        if let Some(rule_index) = self.first_global_local_match(address, RuleEffect::Deny) {
            let decision = rule_decision(rule_index, RuleEffect::Deny, None);
            let _ = host.emit_policy_event(decision.event);
            return Ok(decision);
        }
        if let Some(overlay) = overlay {
            if let Some(rule_index) = first_overlay_local_match(
                self.config.rule_len as u32,
                overlay.rules(),
                address,
                RuleEffect::Deny,
            ) {
                let decision = rule_decision(rule_index, RuleEffect::Deny, None);
                let _ = host.emit_policy_event(decision.event);
                return Ok(decision);
            }
        }

        // Fast path for pure-CIDR/IP configurations with zero datasets:
        // skip dataset queries, lookup initialization, province whitelist, and classification checks.
        if !self.index.has_datasets {
            if let Some(rule_index) = self.first_global_local_match(address, RuleEffect::Allow) {
                let decision = rule_decision(rule_index, RuleEffect::Allow, None);
                let _ = host.emit_policy_event(decision.event);
                return Ok(decision);
            }
            if let Some(overlay) = overlay {
                if let Some(rule_index) = first_overlay_local_match(
                    self.config.rule_len as u32,
                    overlay.rules(),
                    address,
                    RuleEffect::Allow,
                ) {
                    let decision = rule_decision(rule_index, RuleEffect::Allow, None);
                    let _ = host.emit_policy_event(decision.event);
                    return Ok(decision);
                }
            }
            return Ok(self.default_decision());
        }

        let mut lookups = [Lookup::EMPTY; MAX_CLASSIFICATIONS];
        let mut masks = self.index.global_dataset_mask;
        let mut any_query = self.index.has_global_dataset_queries;
        let mut overlay_has_class_deny = false;
        let mut overlay_has_class_allow = false;

        if let Some(overlay) = overlay {
            for rule in overlay.rules() {
                if let Selector::Classification(cls_idx) = rule.selector {
                    let classification = self
                        .config
                        .classifications
                        .get(cls_idx as usize)
                        .ok_or_else(EvaluationError::data_invalid)?;
                    let slot = masks
                        .get_mut(classification.dataset as usize)
                        .ok_or_else(EvaluationError::data_invalid)?;
                    *slot |= 1u64 << classification.index_in_dataset;
                    any_query = true;
                    match rule.action {
                        RuleEffect::Deny => overlay_has_class_deny = true,
                        RuleEffect::Allow => overlay_has_class_allow = true,
                    }
                }
            }
        }

        if any_query {
            self.query_datasets(&masks, host, &mut lookups)?;
        }

        // Step 2: Mainland China province whitelist hard gate.
        if self.index.has_province_whitelist {
            let mut selected = None;
            let mut unknown = None;
            for raw in self
                .config
                .province_whitelist
                .get(..self.config.province_len as usize)
                .unwrap_or(&[])
            {
                let index = *raw as usize;
                let lookup = lookups
                    .get(index)
                    .copied()
                    .ok_or_else(EvaluationError::data_invalid)?;
                if lookup.coverage == DatasetMatchCoverage::Covered && lookup.matched {
                    selected = Some(index);
                    break;
                }
                if lookup.coverage != DatasetMatchCoverage::Covered && unknown.is_none() {
                    unknown = Some(index);
                }
            }
            if selected.is_none() {
                let first = self
                    .config
                    .province_whitelist
                    .first()
                    .copied()
                    .ok_or_else(EvaluationError::data_invalid)?;
                let index = unknown.unwrap_or(first as usize);
                let classification = self
                    .config
                    .classifications
                    .get(index)
                    .copied()
                    .ok_or_else(EvaluationError::data_invalid)?;
                let event = PolicySecurityEvent {
                    code: SecurityEventCode::IpRuleMatch,
                    action: SecurityEventAction::Deny,
                    rule_index: 0,
                    dataset_index: classification.dataset as u32 + 1,
                    classification_index: classification.index_in_dataset as u32 + 1,
                    outbound_index: 0,
                    reason: if unknown.is_some() {
                        SecurityEventReason::CoverageUnknown
                    } else {
                        SecurityEventReason::None
                    },
                    domain_source: PolicyDomainSource::Unspecified,
                };
                let _ = host.emit_policy_event(event);
                return Ok(Evaluation {
                    action: PolicyAction::Deny,
                    event,
                });
            }
        }

        // Step 3: Classification Deny (global then overlay). Local Deny already returned in Step 1.
        for entry in self.index.class_deny() {
            if let Some(decision) = self.eval_classification_rule(
                entry.rule_index as u32,
                RuleEffect::Deny,
                entry.classification,
                &lookups,
            )? {
                let _ = host.emit_policy_event(decision.event);
                return Ok(decision);
            }
        }
        if overlay_has_class_deny {
            if let Some(overlay) = overlay {
                let base = self.config.rule_len as u32;
                for (pos, rule) in overlay.rules().iter().copied().enumerate() {
                    if rule.action != RuleEffect::Deny {
                        continue;
                    }
                    if let Selector::Classification(cls_idx) = rule.selector {
                        if let Some(decision) = self.eval_classification_rule(
                            base + pos as u32 + 1,
                            RuleEffect::Deny,
                            cls_idx,
                            &lookups,
                        )? {
                            let _ = host.emit_policy_event(decision.event);
                            return Ok(decision);
                        }
                    }
                }
            }
        }

        // Step 4: Allow (global then overlay), preserving exact rule-index precedence
        // between local IP/CIDR rules and classification rules.
        let first_global_local = self.first_global_local_match(address, RuleEffect::Allow);
        let local_limit = first_global_local.unwrap_or(u32::MAX);
        for entry in self.index.class_allow() {
            if entry.rule_index as u32 >= local_limit {
                break;
            }
            if let Some(decision) = self.eval_classification_rule(
                entry.rule_index as u32,
                RuleEffect::Allow,
                entry.classification,
                &lookups,
            )? {
                let _ = host.emit_policy_event(decision.event);
                return Ok(decision);
            }
        }
        if let Some(rule_index) = first_global_local {
            let decision = rule_decision(rule_index, RuleEffect::Allow, None);
            let _ = host.emit_policy_event(decision.event);
            return Ok(decision);
        }

        if let Some(overlay) = overlay {
            let base = self.config.rule_len as u32;
            if !overlay_has_class_allow {
                if let Some(rule_index) =
                    first_overlay_local_match(base, overlay.rules(), address, RuleEffect::Allow)
                {
                    let decision = rule_decision(rule_index, RuleEffect::Allow, None);
                    let _ = host.emit_policy_event(decision.event);
                    return Ok(decision);
                }
            } else {
                for (pos, rule) in overlay.rules().iter().copied().enumerate() {
                    if rule.action != RuleEffect::Allow {
                        continue;
                    }
                    let rule_index = base + pos as u32 + 1;
                    match rule.selector {
                        Selector::Ip(expected) => {
                            if expected == address {
                                let decision = rule_decision(rule_index, RuleEffect::Allow, None);
                                let _ = host.emit_policy_event(decision.event);
                                return Ok(decision);
                            }
                        }
                        Selector::Cidr(cidr) => {
                            if cidr.contains(address) {
                                let decision = rule_decision(rule_index, RuleEffect::Allow, None);
                                let _ = host.emit_policy_event(decision.event);
                                return Ok(decision);
                            }
                        }
                        Selector::Classification(cls_idx) => {
                            if let Some(decision) = self.eval_classification_rule(
                                rule_index,
                                RuleEffect::Allow,
                                cls_idx,
                                &lookups,
                            )? {
                                let _ = host.emit_policy_event(decision.event);
                                return Ok(decision);
                            }
                        }
                    }
                }
            }
        }

        Ok(self.default_decision())
    }

    #[inline]
    fn first_global_local_match(&self, address: IpAddress, effect: RuleEffect) -> Option<u32> {
        if address.is_ipv4() {
            let addr = address.ipv4_u32();
            for entry in self.index.v4_slice(effect) {
                if (addr & entry.mask) == entry.network {
                    return Some(entry.rule_index as u32);
                }
            }
        } else {
            let addr = address.ipv6_u128();
            for entry in self.index.v6_slice(effect) {
                if (addr & entry.mask) == entry.network {
                    return Some(entry.rule_index as u32);
                }
            }
        }
        None
    }

    #[inline]
    fn eval_classification_rule(
        &self,
        rule_index: u32,
        effect: RuleEffect,
        cls_idx: u8,
        lookups: &[Lookup; MAX_CLASSIFICATIONS],
    ) -> Result<Option<Evaluation>, EvaluationError> {
        let classification = self
            .config
            .classifications
            .get(cls_idx as usize)
            .copied()
            .ok_or_else(EvaluationError::data_invalid)?;
        let lookup = lookups
            .get(cls_idx as usize)
            .copied()
            .ok_or_else(EvaluationError::data_invalid)?;
        if lookup.coverage != DatasetMatchCoverage::Covered {
            return Err(EvaluationError::coverage(
                classification.dataset as u32 + 1,
                classification.index_in_dataset as u32 + 1,
            ));
        }
        if lookup.matched {
            Ok(Some(rule_decision(
                rule_index,
                effect,
                Some(classification),
            )))
        } else {
            Ok(None)
        }
    }

    #[inline]
    fn default_decision(&self) -> Evaluation {
        Evaluation {
            action: match self.config.default_action {
                RuleEffect::Allow => PolicyAction::Allow,
                RuleEffect::Deny => PolicyAction::Deny,
            },
            event: PolicySecurityEvent {
                code: SecurityEventCode::IpRuleMatch,
                action: match self.config.default_action {
                    RuleEffect::Allow => SecurityEventAction::Allow,
                    RuleEffect::Deny => SecurityEventAction::Deny,
                },
                rule_index: 0,
                dataset_index: 0,
                classification_index: 0,
                outbound_index: 0,
                reason: SecurityEventReason::None,
                domain_source: PolicyDomainSource::Unspecified,
            },
        }
    }

    fn query_datasets<H: HostTransport>(
        &self,
        masks: &[u64; MAX_DATASETS],
        host: &mut HostClient<H, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>,
        lookups: &mut [Lookup; MAX_CLASSIFICATIONS],
    ) -> Result<(), EvaluationError> {
        for dataset_index in 0..self.config.dataset_len as usize {
            let mut mask = masks.get(dataset_index).copied().unwrap_or(0);
            if mask == 0 {
                continue;
            }
            let dataset = self
                .config
                .datasets
                .get(dataset_index)
                .copied()
                .ok_or_else(EvaluationError::data_invalid)?;
            let start = dataset.classification_start as usize;
            let count = dataset.classification_len as usize;
            let mut wire = [WireClassification {
                name: "",
                kind: DatasetClassificationKind::Unspecified,
            }; 64];
            let mut mapping = [0u8; 64];
            let mut length = 0usize;
            while mask != 0 {
                let bit = mask.trailing_zeros() as usize;
                mask &= mask - 1;
                if bit >= count {
                    return Err(EvaluationError::data_invalid());
                }
                let index = start + bit;
                let classification = self
                    .config
                    .classifications
                    .get(index)
                    .ok_or_else(EvaluationError::data_invalid)?;
                *wire
                    .get_mut(length)
                    .ok_or_else(EvaluationError::data_invalid)? = WireClassification {
                    name: classification.name.as_str(),
                    kind: classification.kind,
                };
                *mapping
                    .get_mut(length)
                    .ok_or_else(EvaluationError::data_invalid)? = index as u8;
                length += 1;
            }
            if length == 0 {
                continue;
            }
            let request = DatasetQueryRequest {
                reference: self
                    .references
                    .get(dataset_index)
                    .ok_or_else(EvaluationError::data_invalid)?
                    .borrowed(),
                classifications: wire
                    .get(..length)
                    .ok_or_else(EvaluationError::data_invalid)?,
                max_duration_micros: DATASET_CALL_MICROS,
                max_response_bytes: DATASET_RESPONSE_BYTES,
            };
            let response = host.dataset_query(request).map_err(EvaluationError::host)?;
            if response.status != DatasetQueryStatus::Ok {
                return Err(EvaluationError::dataset_status(
                    response.status,
                    dataset_index as u32 + 1,
                ));
            }
            for item in response.matches() {
                let item = item.map_err(EvaluationError::host)?;
                let global = mapping
                    .get(item.index as usize)
                    .copied()
                    .ok_or_else(EvaluationError::data_invalid)?
                    as usize;
                *lookups
                    .get_mut(global)
                    .ok_or_else(EvaluationError::data_invalid)? = Lookup {
                    matched: item.matched,
                    coverage: item.coverage,
                };
            }
        }
        Ok(())
    }
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
struct Lookup {
    matched: bool,
    coverage: DatasetMatchCoverage,
}

impl Lookup {
    const EMPTY: Self = Self {
        matched: false,
        coverage: DatasetMatchCoverage::Unspecified,
    };
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct Evaluation {
    pub action: PolicyAction,
    pub event: PolicySecurityEvent,
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub struct EvaluationError {
    pub code: RuntimeErrorCode,
    pub event: PolicySecurityEvent,
}

impl EvaluationError {
    fn new(code: RuntimeErrorCode, reason: SecurityEventReason, dataset: u32, class: u32) -> Self {
        Self {
            code,
            event: PolicySecurityEvent {
                code: SecurityEventCode::IpCheckFailure,
                action: SecurityEventAction::Deny,
                rule_index: 0,
                dataset_index: dataset,
                classification_index: class,
                outbound_index: 0,
                reason,
                domain_source: PolicyDomainSource::Unspecified,
            },
        }
    }

    fn host(error: GuestError) -> Self {
        let reason = match error.reason {
            ReasonCode::HostResourceExhausted
            | ReasonCode::HostCallBudgetExceeded
            | ReasonCode::HostResponseBudgetExceeded
            | ReasonCode::HostDeadlineExceeded => SecurityEventReason::BudgetExceeded,
            ReasonCode::HostPermissionDenied => SecurityEventReason::SourceUnauthenticated,
            ReasonCode::InvalidWire | ReasonCode::NonCanonicalWire | ReasonCode::InvalidUtf8 => {
                SecurityEventReason::DataInvalid
            }
            _ => SecurityEventReason::DatasetUnavailable,
        };
        Self::new(map_guest(error), reason, 0, 0)
    }

    fn source_failure(code: RuntimeErrorCode) -> Self {
        let reason = match code {
            RuntimeErrorCode::ResourceExhausted | RuntimeErrorCode::DeadlineExceeded => {
                SecurityEventReason::BudgetExceeded
            }
            RuntimeErrorCode::InvalidArgument | RuntimeErrorCode::Internal => {
                SecurityEventReason::DataInvalid
            }
            _ => SecurityEventReason::SourceUnauthenticated,
        };
        Self::new(map_runtime_failure(code), reason, 0, 0)
    }

    fn source_unauthenticated() -> Self {
        Self::new(
            RuntimeErrorCode::PermissionDenied,
            SecurityEventReason::SourceUnauthenticated,
            0,
            0,
        )
    }

    fn data_invalid() -> Self {
        Self::new(
            RuntimeErrorCode::InvalidArgument,
            SecurityEventReason::DataInvalid,
            0,
            0,
        )
    }

    fn coverage(dataset: u32, class: u32) -> Self {
        Self::new(
            RuntimeErrorCode::Unavailable,
            SecurityEventReason::CoverageUnknown,
            dataset,
            class,
        )
    }

    fn dataset_status(status: DatasetQueryStatus, dataset: u32) -> Self {
        match status {
            DatasetQueryStatus::MissingClassification => Self::new(
                RuntimeErrorCode::Unavailable,
                SecurityEventReason::ClassificationMissing,
                dataset,
                0,
            ),
            DatasetQueryStatus::BudgetExceeded => Self::new(
                RuntimeErrorCode::ResourceExhausted,
                SecurityEventReason::BudgetExceeded,
                dataset,
                0,
            ),
            DatasetQueryStatus::InvalidData => Self::new(
                RuntimeErrorCode::Internal,
                SecurityEventReason::DataInvalid,
                dataset,
                0,
            ),
            _ => Self::new(
                RuntimeErrorCode::Unavailable,
                SecurityEventReason::DatasetUnavailable,
                dataset,
                0,
            ),
        }
    }
}

#[inline]
fn first_overlay_local_match(
    base_rule_len: u32,
    overlay: &[Rule],
    address: IpAddress,
    effect: RuleEffect,
) -> Option<u32> {
    for (pos, rule) in overlay.iter().copied().enumerate() {
        if rule.action == effect && rule.matches_local(address) {
            return Some(base_rule_len + pos as u32 + 1);
        }
    }
    None
}

fn rule_decision(
    rule_index: u32,
    effect: RuleEffect,
    classification: Option<crate::config::Classification>,
) -> Evaluation {
    let (dataset_index, classification_index) = classification
        .map(|value| (value.dataset as u32 + 1, value.index_in_dataset as u32 + 1))
        .unwrap_or((0, 0));
    Evaluation {
        action: match effect {
            RuleEffect::Allow => PolicyAction::Allow,
            RuleEffect::Deny => PolicyAction::Deny,
        },
        event: PolicySecurityEvent {
            code: SecurityEventCode::IpRuleMatch,
            action: match effect {
                RuleEffect::Allow => SecurityEventAction::Allow,
                RuleEffect::Deny => SecurityEventAction::Deny,
            },
            rule_index,
            dataset_index,
            classification_index,
            outbound_index: 0,
            reason: SecurityEventReason::None,
            domain_source: PolicyDomainSource::Unspecified,
        },
    }
}

fn map_guest(error: GuestError) -> RuntimeErrorCode {
    match error.status {
        AbiStatus::InvalidArgument => RuntimeErrorCode::InvalidArgument,
        AbiStatus::PermissionDenied => RuntimeErrorCode::PermissionDenied,
        AbiStatus::ResourceExhausted => RuntimeErrorCode::ResourceExhausted,
        AbiStatus::DeadlineExceeded => RuntimeErrorCode::DeadlineExceeded,
        AbiStatus::Unavailable => RuntimeErrorCode::Unavailable,
        AbiStatus::IncompatibleAbi => RuntimeErrorCode::IncompatibleAbi,
        AbiStatus::Internal | AbiStatus::Ok => RuntimeErrorCode::Internal,
    }
}

fn map_runtime_failure(code: RuntimeErrorCode) -> RuntimeErrorCode {
    if code == RuntimeErrorCode::Unspecified {
        RuntimeErrorCode::Internal
    } else {
        code
    }
}

#[cfg(test)]
mod lifecycle_tests {
    use super::*;
    use nre_policy_guest::{
        DatasetMatch, DatasetQueryStatus, FrameWriter, HostImport, PolicyTrustedSource,
        TrustedSourceAuthority, pack_host_result,
    };

    #[test]
    fn abi_sequence_preserves_initialized_runtime_across_request_resets() {
        let mut initialized = false;
        assert_eq!(init_lifecycle_status(initialized), AbiStatus::Ok);
        initialized = true;

        assert!(initialized);
        assert_eq!(reset_lifecycle_status(false, false), AbiStatus::Ok);
        assert!(initialized);
        assert_eq!(reset_lifecycle_status(false, false), AbiStatus::Ok);
        assert!(initialized);

        assert_eq!(
            init_lifecycle_status(initialized),
            AbiStatus::InvalidArgument
        );
        assert_eq!(
            reset_lifecycle_status(true, false),
            AbiStatus::InvalidArgument
        );
        assert_eq!(
            reset_lifecycle_status(false, true),
            AbiStatus::InvalidArgument
        );
        assert!(!valid_input_allocation(0, 128 << 10));
        assert!(!valid_input_allocation((128 << 10) + 1, 128 << 10));
        assert!(valid_input_allocation(1024, 128 << 10));
    }

    struct StubTransport {
        source_addr: [u8; 16],
        source_len: usize,
        matches: [(bool, DatasetMatchCoverage); 8],
        query_calls: usize,
        emitted_events: usize,
    }

    impl StubTransport {
        fn ipv4(octets: [u8; 4]) -> Self {
            let mut source_addr = [0u8; 16];
            source_addr[..4].copy_from_slice(&octets);
            Self {
                source_addr,
                source_len: 4,
                matches: [(false, DatasetMatchCoverage::Covered); 8],
                query_calls: 0,
                emitted_events: 0,
            }
        }

        fn ipv6(octets: [u8; 16]) -> Self {
            Self {
                source_addr: octets,
                source_len: 16,
                matches: [(false, DatasetMatchCoverage::Covered); 8],
                query_calls: 0,
                emitted_events: 0,
            }
        }
    }

    fn encode_init_frame(config: &[u8], generation: &str) -> [u8; 2048] {
        let mut buf = [0u8; 2048];
        let mut writer = FrameWriter::new(&mut buf);
        writer.write_bytes_field(1, config).unwrap();
        writer.write_string_field(2, "dataset.resolve").unwrap();
        writer.write_string_field(2, "dataset.query").unwrap();
        writer
            .write_string_field(2, "policy.trusted-source")
            .unwrap();
        writer.write_string_field(3, generation).unwrap();
        let len = writer.len();
        buf[2046] = (len >> 8) as u8;
        buf[2047] = len as u8;
        buf
    }

    fn init_request(buf: &[u8; 2048]) -> InitRequest<'_> {
        let len = ((buf[2046] as usize) << 8) | buf[2047] as usize;
        InitRequest::decode(&buf[..len], nre_policy_guest::WireLimits::POLICY_INPUT).unwrap()
    }

    const HANDLE: &str = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa";
    const DIGEST: &str = "sha256:1111111111111111111111111111111111111111111111111111111111111111";

    fn write_dataset_reference(writer: &mut FrameWriter<'_>, source_id: &str) {
        writer.write_string_field(1, HANDLE).unwrap();
        writer.write_string_field(2, "ip-inst").unwrap();
        writer.write_string_field(3, "gen-1").unwrap();
        writer.write_string_field(4, source_id).unwrap();
        writer.write_string_field(5, DIGEST).unwrap();
    }

    impl HostTransport for StubTransport {
        fn call(&mut self, import: HostImport, request: &[u8], response: &mut [u8]) -> u64 {
            match import {
                HostImport::DatasetResolve => {
                    let mut ref_buf = [0u8; 512];
                    let mut ref_writer = FrameWriter::new(&mut ref_buf);
                    write_dataset_reference(&mut ref_writer, "geoip");
                    let ref_len = ref_writer.len();
                    let mut writer = FrameWriter::new(response);
                    writer.write_bytes_field(1, &ref_buf[..ref_len]).unwrap();
                    pack_host_result(AbiStatus::Ok, writer.len() as u32)
                }
                HostImport::ReadTrustedSource => {
                    let src = PolicyTrustedSource {
                        instance_id: "ip-inst",
                        generation: "gen-1",
                        entry_id: "entry-1",
                        peer_address: &self.source_addr[..self.source_len],
                        source_address: &self.source_addr[..self.source_len],
                        authority: TrustedSourceAuthority::Socket,
                    };
                    let mut src_buf = [0u8; 256];
                    let mut sw = FrameWriter::new(&mut src_buf);
                    sw.write_string_field(1, src.instance_id).unwrap();
                    sw.write_string_field(2, src.generation).unwrap();
                    sw.write_string_field(3, src.entry_id).unwrap();
                    sw.write_bytes_field(4, src.peer_address).unwrap();
                    sw.write_bytes_field(5, src.source_address).unwrap();
                    sw.write_varint_field(6, src.authority as u64).unwrap();
                    let src_len = sw.len();
                    let mut writer = FrameWriter::new(response);
                    writer.write_bytes_field(1, &src_buf[..src_len]).unwrap();
                    pack_host_result(AbiStatus::Ok, writer.len() as u32)
                }
                HostImport::DatasetQuery => {
                    self.query_calls += 1;
                    // Count classification entries (field 2, wire type 2 => tag 0x12).
                    let mut count = 0usize;
                    let mut cursor = nre_policy_guest::WireCursor::new(
                        request,
                        nre_policy_guest::WireLimits::POLICY_INPUT,
                    )
                    .unwrap();
                    while let Some(field) = cursor.next_field().unwrap() {
                        if field.number == 2 {
                            count += 1;
                        }
                    }
                    let mut ref_buf = [0u8; 512];
                    let mut ref_writer = FrameWriter::new(&mut ref_buf);
                    write_dataset_reference(&mut ref_writer, "geoip");
                    let ref_len = ref_writer.len();

                    let mut writer = FrameWriter::new(response);
                    writer.write_bytes_field(1, &ref_buf[..ref_len]).unwrap();
                    writer
                        .write_varint_field(2, DatasetQueryStatus::Ok as u64)
                        .unwrap();
                    for idx in 0..count {
                        let (matched, coverage) = self.matches[idx];
                        let item = DatasetMatch {
                            index: idx as u32,
                            matched,
                            coverage,
                        };
                        let mut m_buf = [0u8; 32];
                        let mut mw = FrameWriter::new(&mut m_buf);
                        if item.index != 0 {
                            mw.write_varint_field(1, item.index as u64).unwrap();
                        }
                        if item.matched {
                            mw.write_varint_field(2, 1).unwrap();
                        }
                        mw.write_varint_field(3, item.coverage as u64).unwrap();
                        let m_len = mw.len();
                        writer.write_bytes_field(3, &m_buf[..m_len]).unwrap();
                    }
                    pack_host_result(AbiStatus::Ok, writer.len() as u32)
                }
                HostImport::EmitEvent => {
                    self.emitted_events += 1;
                    pack_host_result(AbiStatus::Ok, 0)
                }
                _ => pack_host_result(AbiStatus::PermissionDenied, 0),
            }
        }
    }

    #[test]
    fn pure_cidr_ipv4_and_ipv6_fast_path_preserves_rule_indices_without_dataset_queries() {
        let cfg = br#"{"schema":"sakullla.ip-policy/v1","default_action":"deny","datasets":[],"province_whitelist":[],"rules":[{"id":"allow-v4","action":"allow","selector":{"type":"cidr","value":"192.0.2.0/24"}},{"id":"deny-v6","action":"deny","selector":{"type":"cidr","value":"2001:db8::/32"}},{"id":"allow-v6","action":"allow","selector":{"type":"ip","value":"2001:db9::1"}}]}"#;
        let frame = encode_init_frame(cfg, "gen-1");
        let state =
            RuntimeState::initialize(init_request(&frame), StubTransport::ipv4([1, 2, 3, 4]))
                .unwrap();

        let mut host = HostClient::<_, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>::new_zeroed(
            StubTransport::ipv4([192, 0, 2, 9]),
        );
        let mut scratch = OverlayScratch::EMPTY;
        let allow_v4 = state
            .evaluate_with_scratch(&[], &mut host, &mut scratch)
            .unwrap();
        assert_eq!(allow_v4.action, PolicyAction::Allow);
        assert_eq!(allow_v4.event.rule_index, 1);
        assert_eq!(host.transport().query_calls, 0);

        host.replace_transport(StubTransport::ipv6([
            0x20, 0x01, 0x0d, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 7,
        ]));
        let deny_v6 = state
            .evaluate_with_scratch(&[], &mut host, &mut scratch)
            .unwrap();
        assert_eq!(deny_v6.action, PolicyAction::Deny);
        assert_eq!(deny_v6.event.rule_index, 2);
        assert_eq!(host.transport().query_calls, 0);

        host.replace_transport(StubTransport::ipv6([
            0x20, 0x01, 0x0d, 0xb9, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1,
        ]));
        let allow_v6 = state
            .evaluate_with_scratch(&[], &mut host, &mut scratch)
            .unwrap();
        assert_eq!(allow_v6.action, PolicyAction::Allow);
        assert_eq!(allow_v6.event.rule_index, 3);
        assert_eq!(host.transport().query_calls, 0);
    }

    #[test]
    fn mixed_local_and_classification_allow_preserves_exact_rule_order_and_coverage_errors() {
        // Rule 1 = classification allow (unknown coverage), Rule 2 = local cidr allow (matches).
        let cfg_class_first = br#"{"schema":"sakullla.ip-policy/v1","default_action":"deny","datasets":[{"id":"geo","source_id":"geoip","classifications":[{"id":"cn","name":"cn","kind":"country"}]}],"province_whitelist":[],"rules":[{"id":"allow-cn","action":"allow","selector":{"type":"classification","dataset_id":"geo","classification_id":"cn"}},{"id":"allow-v4","action":"allow","selector":{"type":"cidr","value":"192.0.2.0/24"}}]}"#;
        let frame1 = encode_init_frame(cfg_class_first, "gen-1");
        let state1 =
            RuntimeState::initialize(init_request(&frame1), StubTransport::ipv4([192, 0, 2, 10]))
                .unwrap();

        let mut t1 = StubTransport::ipv4([192, 0, 2, 10]);
        t1.matches[0] = (false, DatasetMatchCoverage::Unknown);
        let mut host = HostClient::<_, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>::new_zeroed(t1);
        let mut scratch = OverlayScratch::EMPTY;
        let err = state1
            .evaluate_with_scratch(&[], &mut host, &mut scratch)
            .unwrap_err();
        assert_eq!(err.event.reason, SecurityEventReason::CoverageUnknown);
        emit_failure_with_host(err, &mut host);
        assert_eq!(host.transport().emitted_events, 1);

        // Rule 1 = local cidr allow (matches), Rule 2 = classification allow (unknown coverage).
        let cfg_local_first = br#"{"schema":"sakullla.ip-policy/v1","default_action":"deny","datasets":[{"id":"geo","source_id":"geoip","classifications":[{"id":"cn","name":"cn","kind":"country"}]}],"province_whitelist":[],"rules":[{"id":"allow-v4","action":"allow","selector":{"type":"cidr","value":"192.0.2.0/24"}},{"id":"allow-cn","action":"allow","selector":{"type":"classification","dataset_id":"geo","classification_id":"cn"}}]}"#;
        let frame2 = encode_init_frame(cfg_local_first, "gen-1");
        let state2 =
            RuntimeState::initialize(init_request(&frame2), StubTransport::ipv4([192, 0, 2, 10]))
                .unwrap();
        let mut t2 = StubTransport::ipv4([192, 0, 2, 10]);
        t2.matches[0] = (false, DatasetMatchCoverage::Unknown);
        host.replace_transport(t2);
        let res = state2
            .evaluate_with_scratch(&[], &mut host, &mut scratch)
            .unwrap();
        assert_eq!(res.action, PolicyAction::Allow);
        assert_eq!(res.event.rule_index, 1);
        assert_eq!(res.event.dataset_index, 0);
    }

    #[test]
    fn overlay_scratch_reuse_isolates_requests_and_merges_dataset_masks() {
        let cfg = br#"{"schema":"sakullla.ip-policy/v1","default_action":"allow","datasets":[{"id":"geo","source_id":"geoip","classifications":[{"id":"cn","name":"cn","kind":"country"},{"id":"us","name":"us","kind":"country"}]}],"province_whitelist":[],"rules":[]}"#;
        let frame = encode_init_frame(cfg, "gen-1");
        let state =
            RuntimeState::initialize(init_request(&frame), StubTransport::ipv4([203, 0, 113, 5]))
                .unwrap();
        let mut host = HostClient::<_, HOST_REQUEST_BYTES, HOST_RESPONSE_BYTES>::new_zeroed(
            StubTransport::ipv4([203, 0, 113, 5]),
        );
        let mut scratch = OverlayScratch::EMPTY;

        // 1) Overlay with 2 rules: local deny on 203.0.113.5 + classification deny on us.
        let ov1 = br#"{"schema":"sakullla.ip-policy-overlay/v1","rules":[{"id":"ov-cls","action":"deny","selector":{"type":"classification","dataset_id":"geo","classification_id":"us"}},{"id":"ov-ip","action":"deny","selector":{"type":"ip","value":"203.0.113.5"}}]}"#;
        let r1 = state
            .evaluate_with_scratch(ov1, &mut host, &mut scratch)
            .unwrap();
        assert_eq!(r1.action, PolicyAction::Deny);
        assert_eq!(r1.event.rule_index, 2);
        assert_eq!(host.transport().query_calls, 0);

        // 2) Empty overlay must not retain previous overlay rules and makes 0 dataset queries.
        host.replace_transport(StubTransport::ipv4([203, 0, 113, 5]));
        let r2 = state
            .evaluate_with_scratch(&[], &mut host, &mut scratch)
            .unwrap();
        assert_eq!(r2.action, PolicyAction::Allow);
        assert_eq!(r2.event.rule_index, 0);
        assert_eq!(host.transport().query_calls, 0);

        // 3) 1-rule overlay with classification deny (slot 1 from ov1 must NOT leak).
        let mut t3 = StubTransport::ipv4([203, 0, 113, 5]);
        t3.matches[0] = (true, DatasetMatchCoverage::Covered);
        host.replace_transport(t3);
        let ov2 = br#"{"schema":"sakullla.ip-policy-overlay/v1","rules":[{"id":"ov-us","action":"deny","selector":{"type":"classification","dataset_id":"geo","classification_id":"us"}}]}"#;
        let r3 = state
            .evaluate_with_scratch(ov2, &mut host, &mut scratch)
            .unwrap();
        assert_eq!(r3.action, PolicyAction::Deny);
        assert_eq!(r3.event.rule_index, 1);
        assert_eq!(r3.event.dataset_index, 1);
        assert_eq!(r3.event.classification_index, 2);
        assert_eq!(host.transport().query_calls, 1);
    }
}
