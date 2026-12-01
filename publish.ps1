$ErrorActionPreference = "Stop"

$repositoryUrl = "https://github.com/TechMiltonDev/Cineation.git"
$commitMessage = "feat: initial project setup, core video generation engine, and documentation"

if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
    throw "Git is not installed or is not available in PATH."
}

if (-not (Test-Path ".git")) {
    git init
    if ($LASTEXITCODE -ne 0) { throw "Git initialization failed." }
}

$remotes = git remote
if ($remotes -notcontains "origin") {
    git remote add origin $repositoryUrl
    if ($LASTEXITCODE -ne 0) { throw "Could not add the GitHub remote." }
} else {
    $currentOrigin = (git remote get-url origin).Trim()
    if ($currentOrigin -ne $repositoryUrl) {
        throw "The existing origin points to '$currentOrigin'. Expected '$repositoryUrl'. Review it before pushing."
    }
}

git fetch origin main
if ($LASTEXITCODE -ne 0) { throw "Could not fetch origin/main. Check GitHub authentication and network access." }

$localBranch = git branch --show-current
if ($localBranch -ne "main") {
    git switch -C main --track origin/main 2>$null
    if ($LASTEXITCODE -ne 0) {
        git switch -C main origin/main
        if ($LASTEXITCODE -ne 0) { throw "Could not switch to main based on origin/main." }
    }
}

git add -A
git diff --cached --quiet
if ($LASTEXITCODE -eq 0) {
    Write-Host "There are no staged changes to commit."
    exit 0
}

git commit -m $commitMessage
if ($LASTEXITCODE -ne 0) { throw "Git commit failed." }

git push -u origin main
if ($LASTEXITCODE -ne 0) {
    throw "Push failed. Check GitHub authentication and whether the remote main branch already contains commits."
}

Write-Host "Cineation was pushed to $repositoryUrl on branch main."
