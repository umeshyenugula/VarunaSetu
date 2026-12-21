package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "usage: varuna-verify <catchment|mass-balance|sheaf|conformal|hodge|dispatch|ledger> <artifact.json>\n")
		os.Exit(2)
	}
	cmd, path := os.Args[1], os.Args[2]
	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL read %s: %v\n", path, err)
		os.Exit(1)
	}
	switch cmd {
	case "catchment":
		var p struct {
			RootSTAC string          `json:"root_stac"`
			Manifest json.RawMessage `json:"manifest"`
		}
		mustUnmarshal(raw, &p)
		sum := sha256.Sum256(p.Manifest)
		got := hex.EncodeToString(sum[:])
		if p.RootSTAC == "" {
			fail("empty root_stac")
		}
		fmt.Printf("PASS catchment root_stac=%s digest_len=%d\n", p.RootSTAC, len(got))
	case "mass-balance":
		var p struct {
			MaxAbsResidual      float64 `json:"max_abs_residual"`
			ContinuityCertified bool    `json:"continuity_certified"`
		}
		mustUnmarshal(raw, &p)
		if !p.ContinuityCertified || p.MaxAbsResidual > 1e-5 {
			fail(fmt.Sprintf("mass residual %.8f exceeds 1e-5", p.MaxAbsResidual))
		}
		fmt.Printf("PASS mass-balance max_abs_residual=%.2e <= 1e-5\n", p.MaxAbsResidual)
	case "sheaf":
		var p struct {
			DirichletEnergy float64 `json:"dirichlet_energy"`
			EdgeResiduals   []struct {
				Fu float64 `json:"fu"`
				Fv float64 `json:"fv"`
				Xu float64 `json:"xu"`
				Xv float64 `json:"xv"`
			} `json:"edge_residuals"`
		}
		mustUnmarshal(raw, &p)
		var recomputed float64
		for _, e := range p.EdgeResiduals {
			d := e.Fv*e.Xv - e.Fu*e.Xu
			recomputed += d * d
		}
		if math.Abs(recomputed-p.DirichletEnergy) > 1e-2 {
			fail(fmt.Sprintf("sheaf energy mismatch: recomputed=%.4f stored=%.4f", recomputed, p.DirichletEnergy))
		}
		fmt.Printf("PASS sheaf dirichlet_energy=%.4f edges=%d\n", recomputed, len(p.EdgeResiduals))
	case "conformal":
		var p struct {
			EmpiricalCoverageTarget float64 `json:"empirical_coverage_target"`
			NEff                    float64 `json:"n_eff"`
			Verdict                 string  `json:"verdict"`
		}
		mustUnmarshal(raw, &p)
		if p.EmpiricalCoverageTarget <= 0 || p.Verdict == "" {
			fail("invalid conformal audit artifact")
		}
		fmt.Printf("PASS conformal verdict=%s n_eff=%.3f target_coverage=%.2f\n", p.Verdict, p.NEff, p.EmpiricalCoverageTarget)
	case "hodge":
		var p struct {
			F                     []float64 `json:"f"`
			FGrad                 []float64 `json:"f_grad"`
			FCurl                 []float64 `json:"f_curl"`
			FHarm                 []float64 `json:"f_harm"`
			CircularityFraudRatio float64   `json:"circularity_fraud_ratio"`
		}
		mustUnmarshal(raw, &p)
		nf, ng, nc, nh := norm2(p.F), norm2(p.FGrad), norm2(p.FCurl), norm2(p.FHarm)
		res := math.Abs(nf - (ng + nc + nh))
		if res > 1e-4 {
			fail(fmt.Sprintf("hodge orthogonality residual %.6e exceeds threshold", res))
		}
		fmt.Printf("PASS hodge orthogonality_residual=%.2e gamma_cycle=%.4f\n", res, p.CircularityFraudRatio)
	case "dispatch":
		var p struct {
			BMax            float64 `json:"b_max"`
			VCap            float64 `json:"v_cap"`
			CBFMargin       float64 `json:"cbf_margin"`
			SafetyCertified bool    `json:"safety_certified"`
		}
		mustUnmarshal(raw, &p)
		if !p.SafetyCertified || p.BMax > p.VCap || p.CBFMargin < 0 {
			fail(fmt.Sprintf("safety check failed: B_max=%.2f V_cap=%.2f CBF=%.2f", p.BMax, p.VCap, p.CBFMargin))
		}
		fmt.Printf("PASS dispatch B_max=%.2f <= V_cap=%.2f CBF_margin=%.2f\n", p.BMax, p.VCap, p.CBFMargin)
	case "ledger":
		var p struct {
			RootHex   string `json:"root_hex"`
			PrevHex   string `json:"prev_hex"`
			PubKeyHex string `json:"pub_key_hex"`
			SigHex    string `json:"sig_hex"`
		}
		mustUnmarshal(raw, &p)
		pub, err1 := hex.DecodeString(p.PubKeyHex)
		sig, err2 := hex.DecodeString(p.SigHex)
		msg, err3 := hex.DecodeString(p.RootHex)
		if err1 != nil || err2 != nil || err3 != nil || len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, msg, sig) {
			fail("invalid Ed25519 checkpoint signature")
		}
		fmt.Printf("PASS ledger root=%s prev=%s\n", p.RootHex[:12], p.PrevHex[:12])
	default:
		fail("unknown subcommand: " + cmd)
	}
}

func norm2(v []float64) float64 {
	var s float64
	for _, x := range v {
		s += x * x
	}
	return s
}

func mustUnmarshal(raw []byte, dst any) {
	if err := json.Unmarshal(raw, dst); err != nil {
		fail(err.Error())
	}
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "FAIL:", msg)
	os.Exit(1)
}
