package report

import (
	"bytes"
	"encoding/json"
	"github.com/Feng6611/muster/internal/model"
	"strings"
	"testing"
)

func TestRendering(t *testing.T) {
	r := model.Report{Schema: 1, ScanStatus: "partial", Notes: []string{"unsafe\x1b[31m"}, UntrustedText: []string{"third party"}}
	var b bytes.Buffer
	if e := Write(&b, r, "list", false, true); e != nil {
		t.Fatal(e)
	}
	var decoded model.Report
	if e := json.Unmarshal(b.Bytes(), &decoded); e != nil || decoded.Schema != 1 {
		t.Fatal(e)
	}
	b.Reset()
	_ = Write(&b, r, "list", false, false)
	if strings.Contains(b.String(), "\x1b") {
		t.Fatal("terminal injection")
	}
}
