package app

import (
	"context"

	storetypes "cosmossdk.io/store/types"
	upgradetypes "cosmossdk.io/x/upgrade/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	wasmtypes "github.com/CosmWasm/wasmd/x/wasm/types"
)

const (
	// UpgradeName is the exact on-chain upgrade-plan name. Validators must use
	// this same value when governance schedules the upgrade.
	UpgradeName = "v2.0.0"

	// UpgradeCodename is the human-readable release identity.
	UpgradeCodename = "Constellations"

	// UpgradeChainID identifies the production LUXA chain documented by this
	// source tree. It is informational here; the runtime chain ID is configured
	// by the node's genesis/application configuration.
	UpgradeChainID = "luxa-1"
)

// registerUpgradeHandlers registers the coordinated LUXA v2.0.0 migration.
// Any store additions/deletions must be explicitly declared in StoreUpgrades
// before this release is used on a live network.
func (app *App) registerUpgradeHandlers() {
	app.UpgradeKeeper.SetUpgradeHandler(
		UpgradeName,
		func(ctx context.Context, plan upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
			sdkCtx := sdk.UnwrapSDKContext(ctx)

			sdkCtx.Logger().Info(
				"LUXA network upgrade started",
				"chain_id", UpgradeChainID,
				"upgrade", UpgradeName,
				"codename", UpgradeCodename,
				"plan_height", plan.Height,
				"wasm_module", wasmtypes.ModuleName,
			)

			versionMap, err := app.ModuleManager.RunMigrations(ctx, app.Configurator(), fromVM)
			if err != nil {
				sdkCtx.Logger().Error(
					"LUXA network upgrade migration failed",
					"upgrade", UpgradeName,
					"error", err,
				)
				return nil, err
			}

			sdkCtx.Logger().Info(
				"LUXA network upgrade completed",
				"chain_id", UpgradeChainID,
				"upgrade", UpgradeName,
				"codename", UpgradeCodename,
				"module_versions", len(versionMap),
			)
			return versionMap, nil
		},
	)

	upgradeInfo, err := app.UpgradeKeeper.ReadUpgradeInfoFromDisk()
	if err != nil {
		panic(err)
	}

	// This release does not add or delete KV stores relative to the supplied
	// source tree. If the migration plan changes, update this declaration and
	// test the store loader against a production-state copy before deployment.
	if upgradeInfo.Name == UpgradeName && !app.UpgradeKeeper.IsSkipHeight(upgradeInfo.Height) {
		storeUpgrades := storetypes.StoreUpgrades{}
		app.SetStoreLoader(upgradetypes.UpgradeStoreLoader(upgradeInfo.Height, &storeUpgrades))
	}
}
