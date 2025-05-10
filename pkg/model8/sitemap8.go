package model8

type Sitemap8 struct {
	Sitemap []Resource8 `json:"sitemap,omitempty"`
}

func (s *Sitemap8) Init() {
	s.Sitemap = nil
}

func (s *Sitemap8) AddResource8(r8 Resource8) []Resource8 {
	s.Sitemap = append(s.Sitemap, r8)
	return s.Sitemap
}

func (s *Sitemap8) SetHash() {
	for _, r8 := range s.Sitemap {
		r8.SetHash()
	}
}

func (s *Sitemap8) Uniq() {
	seen := make(map[string]bool)
	result := []Resource8{}
	for _, r8 := range s.Sitemap {
		val := string(r8.Hash)
		if _, ok := seen[val]; !ok {
			seen[val] = true
			result = append(result, r8)
		}
	}
	s.Sitemap = result
}
