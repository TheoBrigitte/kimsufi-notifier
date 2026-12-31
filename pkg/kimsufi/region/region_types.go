package region

// AllowedRegions is a list of known regions and their countries.
// Icons are the unicode flags for each country.
var AllowedRegions = Regions{
	{
		DisplayName: "Europe",
		Icon:        "🇪🇺",
		Region:      "europe",
		Endpoint:    "ovh-eu",
		Countries: []Country{
			{
				Code:        "CZ",
				DisplayName: "Czech Republic",
				Icon:        "🇨🇿",
			},
			{
				Code:        "DE",
				DisplayName: "Germany",
				Icon:        "🇩🇪",
			},
			{
				Code:        "ES",
				DisplayName: "Spain",
				Icon:        "🇪🇸",
			},
			{
				Code:        "FI",
				DisplayName: "Finland",
				Icon:        "🇫🇮",
			},
			{
				Code:        "FR",
				DisplayName: "France",
				Icon:        "🇫🇷",
			},
			{
				Code:        "GB",
				DisplayName: "Great Britain",
				Icon:        "🇬🇧",
			},
			{
				Code:        "IE",
				DisplayName: "Ireland",
				Icon:        "🇮🇪",
			},
			{
				Code:        "IT",
				DisplayName: "Italy",
				Icon:        "🇮🇹",
			},
			{
				Code:        "LT",
				DisplayName: "Lithuania",
				Icon:        "🇱🇹",
			},
			{
				Code:        "MA",
				DisplayName: "Morocco",
				Icon:        "🇲🇦",
			},
			{
				Code:        "NL",
				DisplayName: "Netherlands",
				Icon:        "🇳🇱",
			},
			{
				Code:        "PL",
				DisplayName: "Poland",
				Icon:        "🇵🇱",
			},
			{
				Code:        "PT",
				DisplayName: "Portugal",
				Icon:        "🇵🇹",
			},
			{
				Code:        "SN",
				DisplayName: "Senegal",
				Icon:        "🇸🇳",
			},
			{
				Code:        "TN",
				DisplayName: "Tunisia",
				Icon:        "🇹🇳",
			},
		},
	},
	{
		DisplayName: "Canada & others",
		Icon:        "🌐",
		Region:      "canada",
		Endpoint:    "ovh-ca",
		Countries: []Country{
			{
				Code:        "ASIA",
				DisplayName: "Asia",
				Icon:        "🌏",
			},
			{
				Code:        "AU",
				DisplayName: "Australia",
				Icon:        "🇦🇺",
			},
			{
				Code:        "CA",
				DisplayName: "Canada",
				Icon:        "🇨🇦",
			},
			{
				Code:        "IN",
				DisplayName: "India",
				Icon:        "🇮🇳",
			},
			{
				Code:        "QC",
				DisplayName: "Quebec",
				Icon:        "⚜️",
			},
			{
				Code:        "SG",
				DisplayName: "Singapore",
				Icon:        "🇸🇬",
			},
			{
				Code:        "WE",
				DisplayName: "World English",
				Icon:        "🌐",
			},
			{
				Code:        "WS",
				DisplayName: "World Spanish",
				Icon:        "🌎",
			},
		},
	},
	{
		DisplayName: "US",
		Icon:        "🇺🇸",
		Region:      "united-states",
		Endpoint:    "ovh-us",
		Countries: []Country{
			{
				Code:        "US",
				DisplayName: "United States",
				Icon:        "🇺🇸",
			},
		},
	},
}

type Regions []Region

type Region struct {
	DisplayName string
	Icon        string
	Region      string
	Endpoint    string
	Countries   []Country
}

type Country struct {
	Code        string
	DisplayName string
	Icon        string
}
