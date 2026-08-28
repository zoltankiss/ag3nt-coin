#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../chain"
test_file="x/agntcoin/module/zz_pouw_weight_repro_test.go"
trap 'rm -f "$test_file"' EXIT
cat >"$test_file" <<'GO'
package agntcoin

import (
	"encoding/json"
	"testing"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/stretchr/testify/require"
)

func TestPouwWeightedOperationsUseDistinctAppParamKeys(t *testing.T) {
	params := simtypes.AppParams{
		"op_weight_msg_agntcoin_register":  json.RawMessage(`11`),
		"op_weight_msg_agntcoin_faucet":    json.RawMessage(`12`),
		"op_weight_msg_agntcoin_transfer":  json.RawMessage(`13`),
		"op_weight_msg_agntcoin_castvouch": json.RawMessage(`14`),
	}

	ops := AppModule{}.WeightedOperations(module.SimulationState{AppParams: params})
	require.Len(t, ops, 4)
	require.Equal(t, []int{11, 12, 13, 14}, []int{
		ops[0].Weight(),
		ops[1].Weight(),
		ops[2].Weight(),
		ops[3].Weight(),
	})
}
GO
go test ./x/agntcoin/module -run TestPouwWeightedOperationsUseDistinctAppParamKeys -count=1
