#!/usr/bin/env bash

# Immediate exit on failure
set -e

# RELEASE contains only one single line which contains the release git tag of the SDK
# in the following format e.g. release-2026-12-31

expected_tag=$(<".github/RELEASE")

# Check if the tag already exists
if git rev-parse --verify "$expected_tag" &> /dev/null; then
    echo "Tag '$expected_tag' already exists."
else
    # Tag doesn't exist. Create a tag and push it.
    echo "Tag '$expected_tag' does not exist."
    git tag -a "$expected_tag" -m "$expected_tag"
    git push origin tag "$expected_tag"
fi
