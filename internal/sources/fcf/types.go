package fcf

type championshipResponse struct {
	ID           int    `json:"id"`
	Championship string `json:"championship"`
	Start        string `json:"start"`

	Category struct {
		ID       int    `json:"id"`
		Category string `json:"category"`
	} `json:"category"`

	Year struct {
		Year *int `json:"year"`
	} `json:"year"`
}

type phaseResponse struct {
	ID    int    `json:"id"`
	Phase string `json:"phase"`

	Championship struct {
		ID int `json:"id"`
	} `json:"championship"`
}

type clubResponse struct {
	ID       int    `json:"id"`
	Club     string `json:"club"`
	FullName string `json:"fullName"`
	Logo     string `json:"logo"`
}

type roundResponse struct {
	Round struct {
		ID    int    `json:"id"`
		Round string `json:"round"`
	} `json:"round"`

	Games []matchResponse `json:"games"`
}

type matchResponse struct {
	ID       int    `json:"id"`
	DateTime string `json:"dateTime"`

	HomeScore *int `json:"homeScore"`
	AwayScore *int `json:"awayScore"`

	HomeTeam clubResponse `json:"homeTeam"`
	AwayTeam clubResponse `json:"awayTeam"`

	Stadium struct {
		Stadium  string `json:"stadium"`
		Nickname string `json:"nickname"`
	} `json:"stadium"`

	DocumentSummary       string `json:"documentSummary"`
	DocumentBordero       string `json:"documentBordero"`
	DocumentRectification string `json:"documentRectification"`
	CBFCode               string `json:"cbfCode"`
}
