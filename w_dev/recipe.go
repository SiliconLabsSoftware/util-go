/*
Copyright © 2023 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package w_dev

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

const (
	sltRecipesRelDir     = "gui/recipes"
	SltDefaultRecipeName = "full-install"
)

func (ctx *SltContext) recipesDir() string {
	return filepath.Join(filepath.Dir(ctx.sltBinaryLocation), sltRecipesRelDir)
}

// FetchRecipe reads gui/recipes/<recipeName>.toml from the local SLT install.
func (ctx *SltContext) FetchRecipe(recipeName string) (string, error) {
	recipeFile := filepath.Join(ctx.recipesDir(), recipeName+".toml")
	content, err := os.ReadFile(recipeFile)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", recipeFile, err)
	}
	return string(content), nil
}

// FetchFullInstallRecipe reads the default full-install recipe from the local SLT install.
func (ctx *SltContext) FetchFullInstallRecipe() (string, error) {
	return ctx.FetchRecipe(SltDefaultRecipeName)
}

// ListRecipeFileNames returns the names of files in gui/recipes of the local SLT install.
func (ctx *SltContext) ListRecipeFileNames() ([]string, error) {
	recipesDir := ctx.recipesDir()
	entries, err := os.ReadDir(recipesDir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", recipesDir, err)
	}

	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names, nil
}
