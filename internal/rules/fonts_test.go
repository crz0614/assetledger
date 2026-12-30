package rules

import "testing"

func TestMatchHighRiskAndOK(t *testing.T) {
	cases := []struct {
		name string
		risk string
	}{
		{"Helvetica Neue", RiskHighCommercial},
		{"方正兰亭黑", RiskHighCommercial},
		{"微软雅黑", RiskHighCommercial},
		{"Microsoft YaHei", RiskHighCommercial},
		{"Inter", RiskCommercialOK},
		{"思源黑体", RiskCommercialOK},
		{"Source Han Sans SC", RiskCommercialOK},
		{"霞鹜文楷", RiskCommercialOK},
		{"阿里巴巴普惠体", RiskCommercialOK},
		{"JetBrains Mono", RiskCommercialOK},
		{"DIN Next", RiskHighCommercial},
	}
	for _, c := range cases {
		r := MatchFont(c.name)
		if r == nil {
			t.Fatalf("no match for %s", c.name)
		}
		if r.Risk != c.risk {
			t.Fatalf("%s risk=%s want %s (rule %s)", c.name, r.Risk, c.risk, r.ID)
		}
	}
}

func TestShortNameDoesNotOvermatch(t *testing.T) {
	if r := MatchFont("Interstate"); r != nil && r.ID == "inter" {
		t.Fatal("Inter should not match Interstate")
	}
	if r := MatchFont("Lato"); r == nil || r.ID != "lato" {
		t.Fatal("Lato should match")
	}
}

func TestClassifyLicenseText(t *testing.T) {
	b, _ := ClassifyLicenseText("SIL Open Font License 1.1")
	if b != "commercial_ok" {
		t.Fatalf("ofl -> %s", b)
	}
	b, _ = ClassifyLicenseText("GNU Affero General Public License")
	if b != "no_redistribution" {
		t.Fatalf("agpl -> %s", b)
	}
	b, _ = ClassifyLicenseText("CC-BY-4.0 Creative Commons Attribution")
	if b != "attribution_required" {
		t.Fatalf("cc-by -> %s", b)
	}
}
