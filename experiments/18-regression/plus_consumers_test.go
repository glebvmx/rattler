//go:build stand && plus && consumers

// SPDX-License-Identifier: Apache-2.0

package regression

import "testing"

func TestCandidatePlusConsumers(t *testing.T) {
	runConsumers(t, []compiler{plusCompiler(t)}, networkFixtures(t))
}
