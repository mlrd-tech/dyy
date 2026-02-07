// Copyright 2026 mlrd.tech, Inc.
// http://www.apache.org/licenses/LICENSE-2.0

package main

import (
	"bufio"
	"fmt"
	"html"
	"os"
	"regexp"
	"strings"
)

type YAMLLine struct {
	LineNum    int
	Content    string
	Comment    string
	AnchorID   string // Anchor ID extracted from {id} in comment
	Level      int
	SectionEnd int // End line number for this section (if it's a section header)
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: dyy YAML DOCS\n")
		fmt.Fprintf(os.Stderr, "Example: dyy config.yaml docs.md > output.html\n")
		os.Exit(1)
	}
	yamlFile := os.Args[1]
	docsFile := os.Args[2]

	// Parse docs and YAML files
	docs, err := parseDocs(docsFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading docs: %v\n", err)
		os.Exit(1)
	}
	lines, err := parseYAML(yamlFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading YAML: %v\n", err)
		os.Exit(1)
	}

	// Calculate section line ranges from YAML to make doc headers like
	// "[Lines 20-45] MySQL"
	calculateSectionRanges(lines)

	// Generate HTML with docs and print to STDOUT
	fmt.Println(generateHTML(lines, docs))
}

func parseDocs(filename string) (map[string]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	docs := make(map[string]string)
	scanner := bufio.NewScanner(file)

	var currentHeader string
	var currentContent strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		// Check if this is a header line (starts with "# ")
		if strings.HasPrefix(line, "# ") {
			// Save previous section if exists
			if currentHeader != "" {
				docs[currentHeader] = strings.TrimSpace(currentContent.String())
			}

			// Start new section
			currentHeader = strings.TrimSpace(strings.TrimPrefix(line, "# "))
			currentContent.Reset()
		} else if currentHeader != "" {
			// Add line to current section content
			currentContent.WriteString(line)
			currentContent.WriteString("\n")
		}
	}

	// Save last section
	if currentHeader != "" {
		docs[currentHeader] = strings.TrimSpace(currentContent.String())
	}

	return docs, scanner.Err()
}

func parseYAML(filename string) ([]YAMLLine, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []YAMLLine
	scanner := bufio.NewScanner(file)
	lineNum := 1

	for scanner.Scan() {
		fullLine := scanner.Text()
		content, comment, anchorID := parseYAMLLine(fullLine)
		level := getIndentLevel(fullLine)

		lines = append(lines, YAMLLine{
			LineNum:  lineNum,
			Content:  content,
			Comment:  comment,
			AnchorID: anchorID,
			Level:    level,
		})
		lineNum++
	}

	return lines, scanner.Err()
}

func calculateSectionRanges(lines []YAMLLine) {
	// For each line with a comment, calculate its section range
	for i := range lines {
		if lines[i].Comment == "" {
			continue // Not a section header
		}

		// Find the end of this section
		sectionLevel := lines[i].Level
		endLine := lines[i].LineNum // Default to same line

		// Look ahead to find where this section ends
		for j := i + 1; j < len(lines); j++ {
			// Section ends when we encounter:
			// 1. A non-blank line at the same or higher level (less indented or equal)
			// 2. End of file (handled by default)
			if strings.TrimSpace(lines[j].Content) != "" && lines[j].Level <= sectionLevel {
				endLine = lines[j].LineNum - 1
				break
			}
			// If we reach the end of the file, include all remaining lines
			if j == len(lines)-1 {
				endLine = lines[j].LineNum
			}
		}

		// If no next section found, section extends to end of file
		if endLine == lines[i].LineNum && i < len(lines)-1 {
			endLine = lines[len(lines)-1].LineNum
		}

		// Exclude trailing blank lines from the section range
		for endLine > lines[i].LineNum {
			// Find the line object for endLine
			lineIdx := -1
			for k := range lines {
				if lines[k].LineNum == endLine {
					lineIdx = k
					break
				}
			}
			if lineIdx >= 0 && strings.TrimSpace(lines[lineIdx].Content) == "" {
				endLine--
			} else {
				break
			}
		}

		lines[i].SectionEnd = endLine
	}
}

func parseYAMLLine(line string) (content, comment, anchorName string) {
	// Find comment (# outside of quotes)
	inQuotes := false
	quoteChar := rune(0)

	for i, ch := range line {
		if ch == '"' || ch == '\'' {
			if !inQuotes {
				inQuotes = true
				quoteChar = ch
			} else if ch == quoteChar {
				inQuotes = false
			}
		}

		if ch == '#' && !inQuotes {
			content = strings.TrimRight(line[:i], " \t")
			comment = strings.TrimSpace(line[i+1:])
			content = replaceLeadingSpaces(content)

			// Extract anchor ID from {id} pattern at end of comment
			comment, anchorName = extractAnchorName(comment)
			return
		}
	}

	content = line
	content = replaceLeadingSpaces(content)
	return
}

var reAnchorName = regexp.MustCompile(`\s*\{(\w+)\}$`)

// extractAnchorName extracts anchor name {n} pattern at end of string.
// Returns the cleaned string and the anchor name, if any. The name is
// used for heading anchors like <a name="n">Header</a>.
func extractAnchorName(s string) (string, string) {
	matches := reAnchorName.FindStringSubmatch(s)
	if len(matches) == 0 {
		return s, "" // no match
	}
	return reAnchorName.ReplaceAllString(s, ""), matches[1]
}

// replaceLeadingSpaces replaces leading spaces with &nbsp; to preserve YAML
// indention in HTML output.
func replaceLeadingSpaces(s string) string {
	leadingSpaces := 0
	for _, ch := range s {
		if ch == ' ' {
			leadingSpaces++
		} else {
			break
		}
	}

	if leadingSpaces == 0 {
		return s
	}

	return strings.Repeat("&nbsp;", leadingSpaces) + s[leadingSpaces:]
}

func getIndentLevel(line string) int {
	spaces := 0
	for _, ch := range line {
		if ch == ' ' {
			spaces++
		} else if ch == '\t' {
			spaces += 2
		} else {
			break
		}
	}
	return spaces / 2
}

func generateHTML(lines []YAMLLine, docs map[string]string) string {
	var sb strings.Builder

	sb.WriteString(`<div class="dyy-container"> <!-- Generated with dyy (Document Your YAML) ~ https://github.com/mlrd-tech/dyy -->
`)

	// Track doc section count for z-index assignment
	docSectionCount := 0

	// Generate a row for each YAML line
	for _, line := range lines {
		sb.WriteString(fmt.Sprintf(`  <div class="line" data-line-num="%d">
`, line.LineNum))
		sb.WriteString(`    <div class="yaml-section">
`)
		sb.WriteString(fmt.Sprintf(`      <div class="yaml-line">%s</div>`, formatYAMLLine(line)))
		sb.WriteString(`
    </div>
`)

		// Right side: documentation panel
		if line.Comment != "" {
			// Line has a comment - create documentation section
			zIndex := 99 - docSectionCount
			docSectionCount++

			sb.WriteString(`    <div class="doc-panel">
`)
			sb.WriteString(fmt.Sprintf(`      <div class="doc-section" data-start-line="%d" data-end-line="%d">
`, line.LineNum, line.SectionEnd))
			sb.WriteString(`        <div class="doc-header" onclick="toggleDoc(this)">
`)
			sb.WriteString(`          <span class="doc-toggle">▶</span>
`)
			// Show line range for sections
			lineRef := ""
			if line.SectionEnd > line.LineNum {
				lineRef = fmt.Sprintf("Lines %d-%d", line.LineNum, line.SectionEnd)
			} else {
				lineRef = fmt.Sprintf("Line %d", line.LineNum)
			}
			sb.WriteString(fmt.Sprintf(`          <span class="doc-line-ref">%s</span>
`, lineRef))
			sb.WriteString(fmt.Sprintf(`          %s
`, html.EscapeString(line.Comment)))
			sb.WriteString(`        </div>
`)
			sb.WriteString(fmt.Sprintf(`        <div class="doc-content" style="z-index: %d;">
`, zIndex))
			// Look for documentation matching this comment
			if docContent, found := docs[line.Comment]; found {
				sb.WriteString(`          <div class="doc-text">

`)
				sb.WriteString(docContent)
				sb.WriteString(`
</div>
`)
			} else {
				sb.WriteString(`          <!-- No documentation found for this section -->
`)
			}
			sb.WriteString(`        </div>
`)
			sb.WriteString(`      </div>
`)
			sb.WriteString(`    </div>
`)
		} else {
			// No comment - empty right side
			sb.WriteString(`    <div class="doc-panel"></div>
`)
		}

		sb.WriteString(`  </div>
`)
	}

	sb.WriteString(`</div>

`)

	// Add JavaScript for toggle functionality
	sb.WriteString(`<script>
function toggleDoc(header) {
  const content = header.nextElementSibling;
  const toggle = header.querySelector('.doc-toggle');

  if (content.classList.contains('expanded')) {
    content.classList.remove('expanded');
    toggle.classList.remove('expanded');
    header.classList.remove('expanded');
  } else {
    content.classList.add('expanded');
    toggle.classList.add('expanded');
    header.classList.add('expanded');
  }
}

// Highlight YAML lines when hovering over documentation
document.querySelectorAll('.doc-section').forEach(section => {
  section.addEventListener('mouseenter', function() {
    const startLine = parseInt(this.getAttribute('data-start-line'));
    const endLine = parseInt(this.getAttribute('data-end-line'));

    // Highlight all rows in the section range
    document.querySelectorAll('.line').forEach(row => {
      const lineNum = parseInt(row.getAttribute('data-line-num'));
      if (lineNum >= startLine && lineNum <= endLine) {
        const yamlSection = row.querySelector('.yaml-section');
        if (yamlSection) {
          yamlSection.style.background = 'var(--dyy-hl)';
        }
      }
    });
  });

  section.addEventListener('mouseleave', function() {
    const startLine = parseInt(this.getAttribute('data-start-line'));
    const endLine = parseInt(this.getAttribute('data-end-line'));

    // Remove highlight from all rows in the section range
    document.querySelectorAll('.line').forEach(row => {
      const lineNum = parseInt(row.getAttribute('data-line-num'));
      if (lineNum >= startLine && lineNum <= endLine) {
        const yamlSection = row.querySelector('.yaml-section');
        if (yamlSection) {
          yamlSection.style.background = '';
        }
      }
    });
  });
});
</script>
`)

	return sb.String()
}

func formatYAMLLine(line YAMLLine) string {
	if line.AnchorID != "" {
		return fmt.Sprintf(`<span class="line-number">%d</span><a name="%s"><span class="setting">%s</span></a>`,
			line.LineNum,
			line.AnchorID,
			line.Content,
		)
	}
	return fmt.Sprintf(`<span class="line-number">%d</span><span class="setting">%s</span>`,
		line.LineNum,
		line.Content,
	)
}
