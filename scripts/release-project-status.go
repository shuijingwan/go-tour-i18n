// Render the existing project status contract for the HTTP verifier.
package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/tour"
	"golang.org/x/net/html"
)

func run(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("expected locale and sealed content directory")
	}
	locale, content := args[0], os.DirFS(args[1])
	published, _, err := tour.ProjectPanels(locale, content)
	if err != nil {
		return err
	}
	// Both panels must use the sealed release's upstream source identity.
	raw, err := fs.ReadFile(content, "tour/site-metadata.json")
	if err != nil {
		return err
	}
	var metadata tour.SiteMetadata
	if err := json.Unmarshal(raw, &metadata); err != nil {
		return err
	}
	development, _, err := tour.SourceProjectPanels(locale, metadata.UpstreamCommit)
	if err != nil {
		return err
	}
	panels := map[string]string{}
	for name, node := range map[string]*html.Node{"development": development, "published": published} {
		var out strings.Builder
		if err := html.Render(&out, node); err != nil {
			return err
		}
		panels[name] = out.String()
	}
	return json.NewEncoder(os.Stdout).Encode(panels)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
