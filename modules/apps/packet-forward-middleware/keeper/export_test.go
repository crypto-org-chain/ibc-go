// SPDX-License-Identifier: Apache-2.0

package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k *Keeper) UnescrowToken(ctx sdk.Context, token sdk.Coin) {
	k.unescrowToken(ctx, token)
}
