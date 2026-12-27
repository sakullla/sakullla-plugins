package ippolicy

import (
	"context"
	"net/url"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

// The browser needs only the targets for the selector. Never send other nodes'
// overlays, or a copy of the entire global configuration with every selection.
type entryChoice struct {
	Entry pluginsdk.PolicyEntryTarget `json:"entry"`
}

type entrySection struct {
	Ready   bool           `json:"ready"`
	Entries *[]entryChoice `json:"entries,omitempty"`
	AtLimit bool           `json:"entries_at_limit,omitempty"`
	Entry   *entryDetail   `json:"entry,omitempty"`
	Overlay *EntryOverlay  `json:"entry_overlay,omitempty"`
}

type entryDetail struct {
	Entry   pluginsdk.PolicyEntryTarget         `json:"entry"`
	Desired pluginsdk.PolicySettingsSnapshot    `json:"desired"`
	Node    *pluginsdk.PolicySettingsNodeStatus `json:"node,omitempty"`
}

func nodeEntries(entries []pluginsdk.PolicyEntrySnapshot, node string) []entryChoice {
	out := make([]entryChoice, 0)
	for i := range entries {
		if entries[i].Entry.NodeID == node {
			out = append(out, entryChoice{Entry: entries[i].Entry})
		}
	}
	return out
}

func (controller *Controller) entrySection(ctx context.Context, query url.Values) (entrySection, error) {
	node, token := query.Get("node_id"), query.Get("entry_token")
	if pluginsdk.ValidatePolicyIdentity(node) != nil {
		return entrySection{}, ErrInvalidConfig
	}
	var response entrySection
	var selected pluginsdk.PolicyEntrySnapshot
	if query.Get("section") == "entry" {
		target := pluginsdk.PolicyEntryTarget{
			NodeID: node, Kind: query.Get("entry_kind"), ID: query.Get("entry_id"), Token: token,
		}
		if token == "" || target.Validate() != nil {
			return entrySection{}, ErrInvalidConfig
		}
		// The Host resolves the live entry, checks its token and stage, and
		// authorizes the caller. inspectPolicy also validates response identity.
		current, err := controller.inspectPolicy(ctx, &target)
		if err != nil {
			return entrySection{}, err
		}
		selected = pluginsdk.PolicyEntrySnapshot{
			Entry: *current.Entry, Desired: current.Desired, Overlay: current.Overlay, Node: current.Node,
		}
	} else {
		listed, err := controller.listPolicyEntries(ctx)
		if err != nil {
			return entrySection{}, err
		}
		choices := nodeEntries(listed.Entries, node)
		response.Entries = &choices
		response.AtLimit = len(listed.Entries) == pluginsdk.PolicyControlListMaxEntries
		if token != "" {
			for i := range listed.Entries {
				entry := &listed.Entries[i]
				if entry.Entry.NodeID == node && entry.Entry.Token == token {
					selected = *entry
					break
				}
			}
		}
	}
	if selected.Entry.Token != "" {
		// rememberConfig replaces the entire immutable snapshot under the lock.
		controller.mu.RLock()
		config := controller.config
		controller.mu.RUnlock()
		overlay, err := ParseEntryOverlay(selected.Overlay, config)
		if err != nil {
			return entrySection{}, ErrUnavailable
		}
		response.Entry = &entryDetail{Entry: selected.Entry, Desired: selected.Desired, Node: selected.Node}
		response.Overlay = &overlay
	}
	response.Ready = true
	return response, nil
}
