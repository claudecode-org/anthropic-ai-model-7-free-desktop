package main

import (
	"flag"
	"fmt"
	"model7eval/internal/evals"
)

func main() {
	prof := flag.String("profile", "configs/rsp_v34_profile.json", "RSP v3.4 profile JSON")
	flag.Parse()

	a := evals.DefaultModel7Rsp34()
	fmt.Printf("Model 7 RSP v3.4 (%s) | public=%t | misalignment=%s | ai_rd=%s | no_cot_audit=%t\n",
		*prof, a.PublicAPI, a.MisalignmentRisk, a.AutomatedAiRnd, a.NoCotAudit)
}
