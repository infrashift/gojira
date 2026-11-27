// Project allowlist layer for whac-a-leak (whac).
// Only verified non-secret false positives belong here; never allowlist real secrets.
package whac

allowlist: fingerprints: {
	"whac1:2247e3a887ca1270ca433db8e0a692dbc17a75ccd9f34ca067c6664b72beb0b6": "Unit test fixture using synthetic token string in internal/cli/cli_test.go"
	"whac1:3bdb9bc0b4987187d3100c2052329c92cbe0c21aeb520f6bd2dda4cf028815b9": "Go struct field assignment AuthMode: strings.TrimSpace(...) in internal/cli/cmd_config_api.go"
	"whac1:1ba9a1fbbd06888149a3b2c46dc894e9d01444857b70258e11575ecf479dbf4a": "Go variable assignment author := c.Author.DisplayName in internal/cli and internal/mcpserver"
	"whac1:f50dbd9a98749b384635ba4304fd7daf1cfd9abca67a388a53c90efdba8d682d": "Unit test fixture using synthetic token string in internal/jira/client_test.go"
	"whac1:97d46db875ac0515a9d96ad78adc112ce16fa5ee3ea281e5e0bff4df84e03d76": "Go struct field assignment AuthMode: config.AuthBasic in unit tests"
	"whac1:fe03047c56c761cc6de6c785d1415969b4460fff2bef8f997206c0ef24666000": "Unit test fixture using synthetic token string in internal/mcpserver/server_test.go"
	"whac1:033d9a35c8c8bcbb5210ad32517df8c2e58182cfa4a45a20186c0dea752693d8": "Shell command substitution reading local token file path in scripts/uat.sh"
	"whac1:151a302edf7d589c7c56bcd0b79819e8a25d9663e8e72b41d2290917ee529074": "Go constant AuthBasic = jiraclient.AuthBasic (the name of an auth mode) in internal/config/config.go"
	"whac1:766dfc38a08c0a53d0f499deb2087b72d2ec0c6c78b1c872b198e584b92f0de8": "Go constant AuthPAT = jiraclient.AuthPAT (the name of an auth mode) in internal/config/config.go"
	"whac1:dcd16f5a25bf40c1825c6ba018521ec0d6b65bea03355bc909a20c143741a4c4": "Go struct field Author: &jiraclient.User{...} in TUI test fixtures"
	"whac1:1cf58a8f439f3c27e9fd16a42fe048962c2e92f933ab89b6944dc3650a870339": "AWS documentation example key ID (not a credential) in the TUI UAT page of commit fcc34bc; the page no longer holds it"
}
