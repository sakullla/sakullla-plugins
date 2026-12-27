package catalog

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

type tagPlatform struct {
	Arch    string `json:"architecture"`
	Variant string `json:"variant,omitempty"`
}

type tagSummary struct {
	Name    string        `json:"name"`
	Size    int64         `json:"full_size,omitempty"`
	Updated string        `json:"last_updated,omitempty"`
	Images  []tagPlatform `json:"images,omitempty"`
}

// compactTags projects once per cache fill. A multi-platform tag can have
// dozens of full image records, but the picker only needs architecture and
// variant. Bound decoding to the same page and image limits as the catalog
// and picker so even a page of empty objects has bounded allocation.
func compactTags(body []byte) ([]byte, error) {
	var page struct {
		Count   int64  `json:"count"`
		Next    string `json:"next"`
		Results *[100]*struct {
			Name    string          `json:"name"`
			Size    int64           `json:"full_size"`
			Updated string          `json:"last_updated"`
			Images  [48]tagPlatform `json:"images"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &page); err != nil {
		return nil, err
	}
	if page.Results == nil || page.Count < 0 {
		return nil, errors.New("invalid tag page")
	}
	rows := make([]tagSummary, 0, min(page.Count, int64(len(page.Results))))
	for _, item := range page.Results {
		if item == nil || len(item.Name) == 0 || len(item.Name) > 128 {
			continue
		}
		date, _, _ := strings.Cut(item.Updated, "T")
		row := tagSummary{Name: item.Name, Size: item.Size}
		if len(date) == 10 {
			row.Updated = date
		}
		for _, platform := range item.Images {
			if platform.Arch == "" || platform.Arch == "unknown" || len(platform.Arch) > 32 || len(platform.Variant) > 32 || slices.Contains(row.Images, platform) {
				continue
			}
			row.Images = append(row.Images, platform)
		}
		rows = append(rows, row)
	}
	return json.Marshal(struct {
		Count   int64        `json:"count"`
		Next    bool         `json:"next"`
		Results []tagSummary `json:"results"`
	}{page.Count, page.Next != "", rows})
}
