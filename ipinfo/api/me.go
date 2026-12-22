package api

// Me is what the API knows about the token a request is made with: its
// usage and the limits of each feature it has access to.
type Me struct {
	Token    string   `json:"token"`
	Requests Requests `json:"requests"`
	Features Features `json:"features"`
}

// Requests is the token's usage.
type Requests struct {
	Day       int `json:"day"`
	Month     int `json:"month"`
	Limit     int `json:"limit"`
	Remaining int `json:"remaining"`
}

// Limit is a feature's request limits.
type Limit struct {
	Daily   int `json:"daily"`
	Monthly int `json:"monthly"`
}

// Features are the limits of each feature.
type Features struct {
	Core          Limit `json:"core"`
	Asn           Limit `json:"asn"`
	BasicAsn      Limit `json:"basic_asn"`
	Privacy       Limit `json:"privacy"`
	Company       Limit `json:"company"`
	Carrier       Limit `json:"carrier"`
	Ranges        Limit `json:"ranges"`
	Abuse         Limit `json:"abuse"`
	HostedDomains Limit `json:"hosted_domains"`
	Hostio        Limit `json:"hostio"`
	Whois         Limit `json:"whois"`
}

// Me returns the details of the client's token. A token the API doesn't
// accept is an error for which IsAuthError is true.
func (c *Client) Me() (*Me, error) {
	var me Me
	if err := c.getJSON(c.SiteURL+"/me", &me); err != nil {
		return nil, err
	}

	return &me, nil
}
