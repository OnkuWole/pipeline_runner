#!/bin/bash

# Setup script to create example Python scripts for the DAGs

set -e

echo "Setting up example Python scripts..."

mkdir -p scripts

# Create extract.py
cat > scripts/extract.py << 'EOF'
#!/usr/bin/env python3
"""Extract data from a source."""

import time
import random

print("Starting data extraction...")
time.sleep(1)

# Simulate extraction
records = random.randint(1000, 5000)
print(f"Extracted {records} records from source")

time.sleep(0.5)
print("Extraction complete!")
EOF

# Create transform.py
cat > scripts/transform.py << 'EOF'
#!/usr/bin/env python3
"""Transform extracted data."""

import time
import random

print("Starting data transformation...")
time.sleep(1.5)

# Simulate transformation
transformations = ["Normalize", "Deduplicate", "Enrich", "Validate"]
for t in transformations:
    print(f"  Applying {t}...")
    time.sleep(0.3)

records_out = random.randint(800, 4500)
print(f"Transformed {records_out} records")
print("Transformation complete!")
EOF

# Create load.py
cat > scripts/load.py << 'EOF'
#!/usr/bin/env python3
"""Load data to warehouse."""

import time
import random

print("Starting data load to warehouse...")
time.sleep(1)

# Simulate loading
batches = random.randint(5, 20)
print(f"Loading in {batches} batches...")

for i in range(batches):
    time.sleep(0.2)
    print(f"  Batch {i+1}/{batches} loaded")

print("Load complete!")
EOF

chmod +x scripts/*.py

echo "✓ Python scripts created in scripts/ directory"
echo ""
echo "Created files:"
echo "  - scripts/extract.py"
echo "  - scripts/transform.py"
echo "  - scripts/load.py"
echo ""

