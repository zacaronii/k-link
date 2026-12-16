# Builds the offline simulator page from the same template, styles, command
# catalog and script that K-Link.exe embeds, with the demo session token.
# Usage: .\Build-Simulator.ps1 [-Source <folder>] [-Out <file>]
param(
  [string]$Source = $PSScriptRoot,
  [string]$Out = (Join-Path (Split-Path $PSScriptRoot -Parent) 'K-Link Simulator.html')
)
$ErrorActionPreference = 'Stop'
function Read-Utf8([string]$name) { [IO.File]::ReadAllText((Join-Path $Source $name), [Text.Encoding]::UTF8) }
$html = (Read-Utf8 'index.html').Replace('__CATALOG__', (Read-Utf8 'commands.json'))
$html = $html.Replace('__CSS__', (Read-Utf8 'style.css')).Replace('__JS__', (Read-Utf8 'app.js'))
$html = $html.Replace('__TOKEN__', 'demo')
[IO.File]::WriteAllText($Out, $html, (New-Object Text.UTF8Encoding $false))
Write-Host "Wrote $Out"
