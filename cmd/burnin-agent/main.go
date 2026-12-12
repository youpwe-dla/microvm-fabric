package main

import (
"encoding/json"
"fmt"
"os"
"os/exec"
"strconv"
"strings"
)

type BurnInReport struct {
Hostname     string  `json:"hostname"`
KVMAvailable bool    `json:"kvm_available"`
UblkLoaded   bool    `json:"ublk_loaded"`
NVMeRandIOPS float64 `json:"nvme_rand_iops"`
MaxTempC     float64 `json:"max_temp_c"`
Passed       bool    `json:"passed"`
}

func main() {
host, _ := os.Hostname()
report := BurnInReport{Hostname: host}

if _, err := os.Stat("/dev/kvm"); err == nil {
report.KVMAvailable = true
}
if _, err := os.Stat("/dev/ublk-control"); err == nil {
report.UblkLoaded = true
}

fioCmd := exec.Command("fio",
"--name=nvme-burnin", "--filename=/tmp/burnin.dat", "--size=256M",
"--rw=randread", "--bs=4k", "--ioengine=io_uring", "--iodepth=32",
"--runtime=15", "--time_based", "--output-format=json")
if out, err := fioCmd.Output(); err == nil {
var parsed struct {
Jobs []struct {
Read struct {
IOPS float64 `json:"iops"`
} `json:"read"`
} `json:"jobs"`
}
if json.Unmarshal(out, &parsed) == nil && len(parsed.Jobs) > 0 {
report.NVMeRandIOPS = parsed.Jobs[0].Read.IOPS
}
_ = os.Remove("/tmp/burnin.dat")
}

if raw, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp"); err == nil {
if milliC, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64); err == nil {
report.MaxTempC = milliC / 1000.0
}
}

report.Passed = report.KVMAvailable && report.UblkLoaded &&
report.NVMeRandIOPS >= 20000 && report.MaxTempC < 90.0

enc, _ := json.MarshalIndent(report, "", "  ")
fmt.Println(string(enc))
if !report.Passed {
os.Exit(1)
}
}
