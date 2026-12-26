#!/usr/bin/env bash

#------------------------------------------------------------------------------
# @file
# Verifies heading structure across the site.
#
# Every Markdown file under content/en must not contain a level 1, level 5,
# or level 6 heading, and must not skip heading levels. The first heading
# in a file must be a level 2 heading, except in the snippets directory,
# whose files are included beneath headings on other pages. Lines within
# front matter and fenced code blocks are not treated as headings. Reports
# one error message per file per check that does not comply.
#------------------------------------------------------------------------------

#------------------------------------------------------------------------------
# @function
# Displays usage message.
#
# @return string $msg
#   The usage message.
#------------------------------------------------------------------------------
usage() {
  declare msg
  msg=$(cat <<EOT
Verify heading structure across the site: no level 1, level 5, or level 6
headings, and no skipped heading levels.

Run with no arguments to discover and check every Markdown file under
content/en. Alternatively, pass one or more file paths to check specific
files.

Usage:    $(basename "$0") [file ...]

Example:  $(basename "$0") content/en/functions/compare/Eq.md
EOT
  )
  printf "%s\\n" "${msg}"
  exit 1
}

#------------------------------------------------------------------------------
# @function
# Reports whether the given path is within any of the given section
# directories.
#
# @param string $1
#   The path to check.
# @param string $2...
#   Zero or more section directories.
#
# @return bool
#   True if within a section.
#------------------------------------------------------------------------------
in_section() {
  declare -r path="$1"
  shift
  declare section
  for section in "$@"; do
    [[ "${path}" == "${section}"/* ]] && return 0
  done
  return 1
}

#------------------------------------------------------------------------------
# @function
# Prints the ATX headings in the given file, excluding lines within front
# matter and fenced code blocks. A fenced code block opens with three or
# more backticks or tildes, and closes with a fence of the same character
# that is at least as long as the opening fence.
#
# @param string $1
#   The path to the file.
#
# @return string
#   The headings, one per line.
#------------------------------------------------------------------------------
get_headings() {
  declare -r file="$1"
  awk '
    NR == 1 && ($0 == "---" || $0 == "+++") { fm = $0; next }
    fm != "" { if ($0 == fm) fm = ""; next }
    fence == "" && match($0, /^ {0,3}(`{3,}|~{3,})/) {
      s = substr($0, RSTART, RLENGTH); sub(/^ +/, "", s)
      fence = substr(s, 1, 1); len = length(s); next
    }
    fence != "" {
      if (match($0, /^ {0,3}(`{3,}|~{3,}) *$/)) {
        s = substr($0, RSTART, RLENGTH); gsub(/ /, "", s)
        if (substr(s, 1, 1) == fence && length(s) >= len) fence = ""
      }
      next
    }
    /^#{1,6} / { print }
  ' "${file}"
}

#------------------------------------------------------------------------------
# @function
# Reports whether the given headings skip a level, such as a level 4 heading
# directly beneath a level 2 heading. The page title is the level 1 heading,
# so the first heading must be a level 2 heading unless the first heading
# check is disabled.
#
# @param string $1
#   The headings, one per line.
# @param bool $2
#   Whether to check the level of the first heading, either true or false.
#
# @return bool
#   True if the headings skip a level.
#------------------------------------------------------------------------------
skips_heading_level() {
  declare -r headings="$1"
  declare -r check_first="$2"
  awk -v check_first="${check_first}" '
    NF == 0 { next }
    {
      match($0, /^#+/); level = RLENGTH
      if (NR == 1 && check_first != "true") { prev = level; next }
      if (level > (NR == 1 ? 1 : prev) + 1) { found = 1; exit }
      prev = level
    }
    END { exit found ? 0 : 1 }
  ' <<< "${headings}"
}

#------------------------------------------------------------------------------
# @function
# Main function.
#
# With no arguments, discovers every Markdown file under content/en, then
# re-invokes this script with that file list. With one or more arguments,
# checks each given file for a disallowed heading level and for a skipped
# heading level. Reports a separate error message for each check that
# fails.
#
# @param string $@
#   Zero or more file paths to check.
#------------------------------------------------------------------------------
main() {
  # If run with no arguments, discover files and re-run this script with the file list.
  if (( $# == 0 )); then
    find content/en -type f -name "*.md" -print0 | xargs -0 "$0"
    exit $?
  fi

  # Directory, relative to the project root, containing snippets that are
  # included beneath headings on other pages. The first heading in a snippet
  # may be at any permitted level.
  declare -r snippets="content/en/_common"

  declare -i errors=0
  declare check_first file headings

  for file in "$@"; do
    headings=$(get_headings "${file}")

    if grep -qE '^# |^##### |^###### ' <<< "${headings}"; then
      echo "Invalid heading structure in ${file}. Found a level 1, level 5, or level 6 heading."
      errors+=1
    fi

    check_first=true
    in_section "${file}" "${snippets}" && check_first=false
    if skips_heading_level "${headings}" "${check_first}"; then
      echo "Invalid heading structure in ${file}. Found a skipped heading level."
      errors+=1
    fi
  done

  (( errors == 0 ))
}

set -euo pipefail
main "$@"
