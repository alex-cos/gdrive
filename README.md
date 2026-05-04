# gdrive - Google Drive CLI Tool

[![Go Version](https://img.shields.io/badge/Go-1.25%2B-blue)](https://go.dev/)
[![Test Status](https://github.com/alex-cos/gdrive/actions/workflows/test.yml/badge.svg)](https://github.com/alex-cos/gdrive/actions/workflows/test.yml)
[![Lint Status](https://github.com/alex-cos/gdrive/actions/workflows/lint.yml/badge.svg)](https://github.com/alex-cos/gdrive/actions/workflows/lint.yml)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/alex-cos/gdrive)](https://goreportcard.com/report/github.com/alex-cos/gdrive)

A command-line interface tool for easily transferring files to and from Google Drive.

## Features

- Authenticate with Google Drive using OAuth2
- List files in your Google Drive
- Upload files to Google Drive
- Download files from Google Drive
- Delete files from Google Drive
- Rename files in Google Drive
- Get detailed information about files
- Refresh authorization tokens

## Installation

### Prerequisites

- Go 1.25.0 or higher
- Google Cloud Platform account with Drive API enabled

### Build from Source

```bash
# Clone the repository
git clone https://github.com/alex-cos/gdrive.git
```

## Usage

### Authentication

Before using any other commands, you need to authenticate with Google Drive:

```bash
gdrive auth --id YOUR_CLIENT_ID --secret YOUR_CLIENT_SECRET
```

You can also set environment variables:

- `EA_GDRIVE_CLIENT_ID` for your client ID
- `EA_GDRIVE_CLIENT_SECRET` for your client secret

After running the auth command, you'll receive a URL and code. Visit the URL, sign in with your Google account, and enter the code to complete authentication.

### Commands

#### List Files

```bash
# List all files
gdrive list

# List files with filter
gdrive list -f "report"
```

#### Upload File

```bash
# Upload a file
gdrive put local_file.txt

# Upload and specify a Drive file ID to overwrite
gdrive put local_file.txt FILE_ID
```

#### Download File

```bash
# Download a file
gdrive get FILE_ID downloaded_file.txt
```

#### Delete File

```bash
gdrive delete FILE_ID
```

#### Rename File

```bash
gdrive rename FILE_ID new_name.txt
```

#### File Information

```bash
gdrive info FILE_ID
```

#### Refresh Token

```bash
gdrive refresh
```

### Configuration

The tool stores authentication tokens in `temp/token.json` relative to the executable location.

## Environment Variables

- `EA_GDRIVE_CLIENT_ID` - Google Drive API Client ID
- `EA_GDRIVE_CLIENT_SECRET` - Google Drive API Client Secret
