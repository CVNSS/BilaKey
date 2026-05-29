@echo off
setlocal enabledelayedexpansion
cd /d "%~dp0"

set ORG=CVNSS
set REPO=BilaKey
set BRANCH=main

echo ================================================
echo  BilaKey - one command GitHub publisher
echo  Target: https://github.com/%ORG%/%REPO%
echo ================================================
echo.

where git >nul 2>nul
if errorlevel 1 (
  echo ERROR: Git is not installed.
  echo Install: winget install Git.Git
  exit /b 1
)

where gh >nul 2>nul
if errorlevel 1 (
  echo ERROR: GitHub CLI is not installed.
  echo Install: winget install GitHub.cli
  exit /b 1
)

gh auth status >nul 2>nul
if errorlevel 1 (
  echo GitHub CLI is not logged in. Starting login...
  gh auth login
  if errorlevel 1 exit /b 1
)

if not exist .git (
  git init
)

git branch -M %BRANCH%
git add .
git commit -m "Publish BilaKey Unicode-only CVNSS4.0 source" || echo Nothing new to commit.

gh repo view %ORG%/%REPO% >nul 2>nul
if errorlevel 1 (
  echo Creating public repo %ORG%/%REPO% ...
  gh repo create %ORG%/%REPO% --public --source=. --remote=origin --push
  if errorlevel 1 (
    echo.
    echo ERROR: Could not create repository under %ORG%.
    echo Check whether your GitHub account has permission for https://github.com/%ORG%/
    echo Or edit ORG in this file and run again.
    exit /b 1
  )
) else (
  echo Repository already exists. Pushing to origin...
  git remote remove origin >nul 2>nul
  git remote add origin https://github.com/%ORG%/%REPO%.git
  git push -u origin %BRANCH%
  if errorlevel 1 exit /b 1
)

echo.
echo DONE: https://github.com/%ORG%/%REPO%
endlocal
