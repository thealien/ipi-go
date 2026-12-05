package ipinfo

type GeoInfo struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	Region      string  `json:"region"`
	City        string  `json:"city"`
	Postal      string  `json:"postal"`
	Timezone    string  `json:"timezone"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}

type NetworkInfo struct {
	ASN          int    `json:"asn"`
	ASNOrg       string `json:"asn_org"`
	ISP          string `json:"isp"`
	Organization string `json:"org"`
}

type TechnicalInfo struct {
	Version  uint8  `json:"version"`
	Hostname string `json:"hostname"`
}

type Info struct {
	IP        string        `json:"ip"`
	Geo       GeoInfo       `json:"geo"`
	Network   NetworkInfo   `json:"network"`
	Technical TechnicalInfo `json:"technical"`
}
