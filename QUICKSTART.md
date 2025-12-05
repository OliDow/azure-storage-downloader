# Quick Start Guide

## Get Your Azure Connection String

### Option 1: Azure Portal
1. Navigate to your Storage Account
2. Go to **Security + networking** → **Access keys**
3. Click **Show keys**
4. Copy **Connection string** under key1 or key2

### Option 2: Azure CLI
```bash
az storage account show-connection-string \
  --name mystorageaccount \
  --resource-group myresourcegroup
```

## Basic Download

```bash
# Set your connection string as environment variable
export AZURE_CONNECTION_STRING="DefaultEndpointsProtocol=https;AccountName=myaccount;AccountKey=..."

# Download entire container
./azure-downloader \
  -c "$AZURE_CONNECTION_STRING" \
  -n mycontainer \
  -o ./local-backup
```

## Test Before Downloading

```bash
# Dry run to see what will be downloaded
./azure-downloader \
  -c "$AZURE_CONNECTION_STRING" \
  -n mycontainer \
  --dry-run
```

## Common Scenarios

### Download Specific Folder
```bash
# Only download blobs in "documents/2024/"
./azure-downloader \
  -c "$AZURE_CONNECTION_STRING" \
  -n mycontainer \
  -p "documents/2024/" \
  -o ./2024-docs
```

### Resume Interrupted Download
```bash
# Run the same command again - existing files are skipped
./azure-downloader \
  -c "$AZURE_CONNECTION_STRING" \
  -n mycontainer \
  -o ./local-backup
```

### Verbose Mode for Debugging
```bash
./azure-downloader \
  -c "$AZURE_CONNECTION_STRING" \
  -n mycontainer \
  -v
```

## Performance Tips

### Your File Profile: Mostly <20MB
The defaults are optimized for you! Just run:
```bash
./azure-downloader -c "$AZURE_CONNECTION_STRING" -n mycontainer
```

### Slow Downloads?
Try increasing workers:
```bash
./azure-downloader \
  -c "$AZURE_CONNECTION_STRING" \
  -n mycontainer \
  --workers 25
```

### Running Out of Memory?
Reduce workers:
```bash
./azure-downloader \
  -c "$AZURE_CONNECTION_STRING" \
  -n mycontainer \
  --workers 5
```

## Troubleshooting

### Error: "connection string is required"
Make sure you're using `-c` or `--connection-string`:
```bash
./azure-downloader -c "your-connection-string" -n mycontainer
```

### Error: "container does not exist"
- Check container name spelling (case-sensitive)
- Verify connection string is correct
- Ensure you have read permissions

### Downloads Failing
- Check network connection
- Verify connection string hasn't expired (if using SAS)
- Try with `--verbose` flag for detailed errors

## Next Steps

- Read full [README.md](README.md) for advanced options
- Run unit tests: `go test ./...`
- Customize worker settings for your network
- Set up scheduled backups with cron/Task Scheduler

## Support

Questions? Check the [README.md](README.md) troubleshooting section or open an issue.
