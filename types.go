package main

type authFile struct {
	OpenAI oauthCredential `json:"openai"`
}

type oauthCredential struct {
	Type      string `json:"type"`
	MethodID  string `json:"methodID"`
	Access    string `json:"access"`
	Expires   int64  `json:"expires"`
	AccountID string `json:"accountId"`
	Metadata  struct {
		AccountID string `json:"accountID"`
	} `json:"metadata"`
}

type usageResponse struct {
	PlanType  string `json:"plan_type"`
	RateLimit struct {
		Primary   *rateLimitWindow `json:"primary_window"`
		Secondary *rateLimitWindow `json:"secondary_window"`
	} `json:"rate_limit"`
	Credits *credits `json:"credits"`
}

type rateLimitWindow struct {
	UsedPercent        float64 `json:"used_percent"`
	LimitWindowSeconds int64   `json:"limit_window_seconds"`
	ResetAt            int64   `json:"reset_at"`
}

type codexUsageResponse struct {
	RateLimits          *codexRateLimit            `json:"rateLimits"`
	RateLimitsByLimitID map[string]*codexRateLimit `json:"rateLimitsByLimitId"`
}

type codexRateLimit struct {
	Primary   *codexWindow `json:"primary"`
	Secondary *codexWindow `json:"secondary"`
	Credits   *credits     `json:"credits"`
	PlanType  string       `json:"planType"`
}

type codexWindow struct {
	UsedPercent        float64 `json:"usedPercent"`
	WindowDurationMins int64   `json:"windowDurationMins"`
	ResetsAt           int64   `json:"resetsAt"`
}

type credits struct {
	HasCredits bool   `json:"has_credits"`
	Unlimited  bool   `json:"unlimited"`
	Balance    string `json:"balance"`
}

// snapshot is credential-free, so it is safe to cache on disk.
type snapshot struct {
	FiveHour *window  `json:"five_hour,omitempty"`
	Weekly   *window  `json:"weekly,omitempty"`
	Credits  *credits `json:"credits,omitempty"`
	PlanType string   `json:"plan_type,omitempty"`
}

type window struct {
	UsedPercent float64 `json:"used_percent"`
	ResetsAt    int64   `json:"resets_at"`
}

func normalize(usage usageResponse) snapshot {
	result := snapshot{Credits: usage.Credits, PlanType: usage.PlanType}
	for _, candidate := range []*rateLimitWindow{usage.RateLimit.Primary, usage.RateLimit.Secondary} {
		if candidate == nil {
			continue
		}
		item := &window{UsedPercent: candidate.UsedPercent, ResetsAt: candidate.ResetAt}
		switch candidate.LimitWindowSeconds {
		case 5 * 60 * 60:
			result.FiveHour = item
		case 7 * 24 * 60 * 60:
			result.Weekly = item
		}
	}
	return result
}

func normalizeCodex(limit *codexRateLimit) snapshot {
	result := snapshot{Credits: limit.Credits, PlanType: limit.PlanType}
	for _, candidate := range []*codexWindow{limit.Primary, limit.Secondary} {
		if candidate == nil {
			continue
		}
		item := &window{UsedPercent: candidate.UsedPercent, ResetsAt: candidate.ResetsAt}
		switch candidate.WindowDurationMins {
		case 300:
			result.FiveHour = item
		case 10080:
			result.Weekly = item
		}
	}
	return result
}
