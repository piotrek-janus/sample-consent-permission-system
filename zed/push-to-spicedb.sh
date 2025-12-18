#!/bin/bash

# Load environment variables from .env file
if [ -f ../.env ]; then
    export $(cat ../.env | grep -v '^#' | xargs)
else
    echo "Error: .env file not found"
    exit 1
fi

# Check if required environment variables are set
if [ -z "$SPICEDB_ENDPOINT" ] || [ -z "$SPICEDB_TOKEN" ]; then
    echo "Error: SPICEDB_ENDPOINT and SPICEDB_TOKEN must be set in .env file"
    exit 1
fi

echo "Using SpiceDB endpoint: $SPICEDB_ENDPOINT"

# Push schema
echo "Pushing schema..."
zed schema write \
    --endpoint "$SPICEDB_ENDPOINT" \
    --token "$SPICEDB_TOKEN" \
    --insecure=false \
    schema.zed

if [ $? -ne 0 ]; then
    echo "Error: Failed to push schema"
    exit 1
fi

echo "Schema pushed successfully!"

# Push relationships (using touch for idempotency)
echo "Pushing relationships..."

# Read relationships from YAML and create them one by one using touch
while IFS= read -r line; do
    # Skip comments and empty lines
    if [[ "$line" =~ ^[[:space:]]*# ]] || [[ -z "$line" ]] || [[ "$line" =~ ^relationships: ]]; then
        continue
    fi
    
    # Extract the relationship tuple (remove leading "- " and quotes)
    tuple=$(echo "$line" | sed 's/^[[:space:]]*-[[:space:]]*"\(.*\)"[[:space:]]*$/\1/')
    
    if [[ ! -z "$tuple" ]]; then
        # Parse the tuple format: resource#relation@subject
        resource=$(echo "$tuple" | cut -d'#' -f1)
        relation_subject=$(echo "$tuple" | cut -d'#' -f2)
        relation=$(echo "$relation_subject" | cut -d'@' -f1)
        subject=$(echo "$relation_subject" | cut -d'@' -f2)
        
        echo "  Creating: $resource $relation $subject"
        zed relationship touch "$resource" "$relation" "$subject" \
            --endpoint "$SPICEDB_ENDPOINT" \
            --token "$SPICEDB_TOKEN" \
            --insecure=false
        
        if [ $? -ne 0 ]; then
            echo "  Warning: Failed to create relationship, continuing..."
        fi
    fi
done < seed-data.yaml

echo "Relationships pushed successfully!"
echo "Done!"
