package distribution

import "encoding/json"

// UnmarshalJSON accepts both the documented page and the direct item array in the official example.
func (p *BrandItemList) UnmarshalJSON(raw []byte) error {
	if raw[0] == '[' {
		var items []PromotionItemInfo
		if err := json.Unmarshal(raw, &items); err != nil {
			return err
		}
		*p = BrandItemList{ItemList: items}
		return nil
	}
	type page BrandItemList
	return json.Unmarshal(raw, (*page)(p))
}
