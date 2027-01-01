// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"testing"
)

func TestStartupLogLevel(t *testing.T) {
	// Run the CLI in a subprocess because Kong exits when printing help.
	if flag.Arg(0) == "vdisc" {
		os.Args = flag.Args()
		main()
		return
	}

	for _, tc := range []struct {
		args     []string
		wantInfo bool
		wantExit int
	}{
		{[]string{"version"}, true, 0},
		{[]string{"--log-level=warn", "version"}, false, 0},
		{[]string{"--log-level=error", "version"}, false, 0},
		{[]string{"--log-level=warn", "--help"}, false, 1}, // Kong v0.2.0 exits with 1 for help.
	} {
		args := append([]string{"-test.run=^TestStartupLogLevel$", "--", "vdisc"}, tc.args...)
		cmd := exec.Command(os.Args[0], args...)
		// Make maxprocs log regardless of the host's CPU quota.
		cmd.Env = append(os.Environ(), "GOMAXPROCS=2")
		out, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.wantExit {
			t.Errorf("vdisc %v: %v, want exit code %d\n%s", tc.args, err, tc.wantExit, out)
			continue
		}
		if tc.wantExit == 1 && !bytes.Contains(out, []byte("Usage: vdisc")) {
			t.Errorf("vdisc %v: missing help output\n%s", tc.args, out)
		}
		if bytes.Contains(out, []byte("maxprocs:")) != tc.wantInfo {
			t.Errorf("vdisc %v: want maxprocs log=%t\n%s", tc.args, tc.wantInfo, out)
		}
	}
}
