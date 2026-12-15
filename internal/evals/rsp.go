package evals

type RspAssessment struct {
	ModelDesignation string
	PublicAPI        bool
	MisalignmentRisk string
	AutomatedAiRnd   string
	NoCotAudit       bool
}

func DefaultModel7Rsp34() RspAssessment {
	return RspAssessment{
		ModelDesignation: "anthropic-model-7-internal",
		PublicAPI:        false,
		MisalignmentRisk: "low-elevated",
		AutomatedAiRnd:   "uncertain",
		NoCotAudit:       true,
	}
}
