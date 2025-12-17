# Script to update .env file with network configuration and secure passwords

$envFile = ".env"

# Read current .env file
$content = Get-Content $envFile -Raw

# Add NETWORK configuration at the top if not present
if ($content -notmatch "NETWORK=") {
    $content = "# Network Configuration`n# Set to `"mainnet`" or `"testnet`" to switch between networks`nNETWORK=mainnet`n`n" + $content
}

# Update KEYSTORE_PASSWORD
$content = $content -replace "KEYSTORE_PASSWORD=.*", "KEYSTORE_PASSWORD=ofAAUh5Y2V26faiJJv5eeXKV4wwW79BnwJujcUELvh4="

# Update JWT_SECRET
$content = $content -replace "JWT_SECRET=.*", "JWT_SECRET=P7u6Wmk0WWFMYEN16KYcbCYSyhIG+URpmX0Nx91krjc="

# Add testnet URLs if not present
if ($content -notmatch "SUI_TESTNET_RPC_URL") {
    $testnetUrls = @"

# Blockchain RPC URLs - Testnet (used when NETWORK=testnet)
# You can also set these explicitly: SUI_TESTNET_RPC_URL, WALRUS_TESTNET_RPC_URL, etc.
SUI_TESTNET_RPC_URL=https://fullnode.testnet.sui.io:443
WALRUS_TESTNET_RPC_URL=https://walrus.testnet.sui.io
SEAL_TESTNET_RPC_URL=https://seal.testnet.sui.io
OG_TESTNET_RPC_URL=https://rpc.testnet.0g.ai
OG_STORAGE_TESTNET_RPC_URL=https://storage.testnet.0g.ai
XDC_TESTNET_RPC_URL=https://rpc.apothem.network

"@
    $content = $content + $testnetUrls
}

# Update comment for mainnet URLs
$content = $content -replace "# Blockchain RPC URLs", "# Blockchain RPC URLs - Mainnet (used when NETWORK=mainnet or if specific URLs not set)"

# Write updated content
Set-Content -Path $envFile -Value $content

Write-Host ".env file updated successfully!"
Write-Host "- NETWORK configuration added (default: mainnet)"
Write-Host "- KEYSTORE_PASSWORD set to secure random value"
Write-Host "- JWT_SECRET set to secure random value"
Write-Host "- Testnet RPC URLs added"



