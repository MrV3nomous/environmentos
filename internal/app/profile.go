package app

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type ProjectDependency struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Scope   string `json:"scope"`
	Source  string `json:"source"`
}

type ProjectProfile struct {
	Name             string              `json:"name"`
	Version          string              `json:"version,omitempty"`
	Description      string              `json:"description,omitempty"`
	Ecosystems       []string            `json:"ecosystems"`
	Dependencies     []ProjectDependency `json:"dependencies"`
	DependencyCount  int                 `json:"dependencyCount"`
	ManifestCount    int                 `json:"manifestCount"`
	LogoDataURL      string              `json:"logoDataUrl,omitempty"`
	LogoPath         string              `json:"logoPath,omitempty"`
	DetectedServices []DetectedService   `json:"detectedServices"`
}

func (e *Engine) ProjectProfile(projectID string) (ProjectProfile, error) {
	project, err := e.Project(projectID)
	if err != nil {
		return ProjectProfile{}, err
	}

	return discoverProjectProfile(project.RootPath, project.Name), nil
}

func discoverProjectProfile(root, fallbackName string) ProjectProfile {
	profile := ProjectProfile{
		Name:         fallbackName,
		Ecosystems:   []string{},
		Dependencies: []ProjectDependency{},
	}

	if root == "" {
		return profile
	}

	dependencies := make(map[string]ProjectDependency)
	ecosystems := make(map[string]bool)

	addEcosystem := func(name string) {
		if name != "" && !ecosystems[name] {
			ecosystems[name] = true
			profile.Ecosystems = append(profile.Ecosystems, name)
		}
	}

	addDependency := func(name, version, scope, source string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}

		key := strings.ToLower(source + "|" + name)
		dependencies[key] = ProjectDependency{
			Name:    name,
			Version: strings.TrimSpace(version),
			Scope:   scope,
			Source:  source,
		}
	}

	readJSON := func(relative string, target any) bool {
		path := filepath.Join(root, relative)
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 2*1024*1024 {
			return false
		}

		raw, err := os.ReadFile(path)
		if err != nil || json.Unmarshal(raw, target) != nil {
			return false
		}
		return true
	}

	var npm struct {
		Name                 string            `json:"name"`
		Version              string            `json:"version"`
		Description          string            `json:"description"`
		Dependencies         map[string]string `json:"dependencies"`
		DevDependencies      map[string]string `json:"devDependencies"`
		PeerDependencies     map[string]string `json:"peerDependencies"`
		OptionalDependencies map[string]string `json:"optionalDependencies"`
	}

	if readJSON("package.json", &npm) {
		profile.ManifestCount++
		addEcosystem("Node.js")

		if profile.Version == "" {
			profile.Version = npm.Version
		}
		if profile.Description == "" {
			profile.Description = npm.Description
		}

		for name, version := range npm.Dependencies {
			addDependency(name, version, "production", "package.json")
		}
		for name, version := range npm.DevDependencies {
			addDependency(name, version, "development", "package.json")
		}
		for name, version := range npm.PeerDependencies {
			addDependency(name, version, "peer", "package.json")
		}
		for name, version := range npm.OptionalDependencies {
			addDependency(name, version, "optional", "package.json")
		}
	}

	if path := filepath.Join(root, "go.mod"); fileExists(path) {
		if file, err := os.Open(path); err == nil {
			profile.ManifestCount++
			addEcosystem("Go")

			scanner := bufio.NewScanner(file)
			inRequire := false

			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())

				if line == "" || strings.HasPrefix(line, "//") {
					continue
				}

				if strings.HasPrefix(line, "module ") {
					continue
				}

				if strings.HasPrefix(line, "require (") {
					inRequire = true
					continue
				}

				if inRequire && line == ")" {
					inRequire = false
					continue
				}

				if strings.HasPrefix(line, "require ") {
					line = strings.TrimSpace(strings.TrimPrefix(line, "require "))
				} else if !inRequire {
					continue
				}

				fields := strings.Fields(line)
				if len(fields) < 2 {
					continue
				}

				scope := "production"
				if strings.Contains(line, "// indirect") {
					scope = "indirect"
				}

				addDependency(fields[0], fields[1], scope, "go.mod")
			}

			_ = file.Close()
		}
	}

	if path := filepath.Join(root, "Cargo.toml"); fileExists(path) {
		if file, err := os.Open(path); err == nil {
			profile.ManifestCount++
			addEcosystem("Rust")

			scanner := bufio.NewScanner(file)
			section := ""

			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())

				if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
					section = strings.TrimSpace(strings.Trim(line, "[]"))
					continue
				}

				if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(section, "dependencies") {
					continue
				}

				fields := strings.SplitN(line, "=", 2)
				if len(fields) != 2 {
					continue
				}

				name := strings.TrimSpace(fields[0])
				value := strings.TrimSpace(fields[1])

				if name == "" {
					continue
				}

				version := ""
				versionPattern := regexp.MustCompile(`version\s*=\s*"([^"]+)"`)
				match := versionPattern.FindStringSubmatch(value)

				if len(match) > 1 {
					version = match[1]
				} else if strings.HasPrefix(value, `"`) {
					pieces := strings.Split(value, `"`)
					if len(pieces) > 1 {
						version = pieces[1]
					}
				}

				scope := "production"
				if strings.Contains(section, "dev-dependencies") || strings.Contains(section, "build-dependencies") {
					scope = "development"
				}

				addDependency(name, version, scope, "Cargo.toml")
			}

			_ = file.Close()
		}
	}

	pythonRequirement := regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9_.-]*)(?:\[[^\]]+\])?\s*(.*)$`)
	addPythonRequirement := func(value, scope, source string) {
		value = strings.TrimSpace(strings.SplitN(value, ";", 2)[0])
		if value == "" || strings.HasPrefix(value, "#") || strings.HasPrefix(value, "-") {
			return
		}

		match := pythonRequirement.FindStringSubmatch(value)
		if len(match) < 3 {
			return
		}

		version := strings.TrimSpace(match[2])
		addDependency(match[1], version, scope, source)
	}

	if path := filepath.Join(root, "requirements.txt"); fileExists(path) {
		if file, err := os.Open(path); err == nil {
			profile.ManifestCount++
			addEcosystem("Python")

			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				addPythonRequirement(scanner.Text(), "production", "requirements.txt")
			}
			_ = file.Close()
		}
	}

	if path := filepath.Join(root, "pyproject.toml"); fileExists(path) {
		if raw, err := os.ReadFile(path); err == nil && len(raw) <= 2*1024*1024 {
			content := string(raw)
			profile.ManifestCount++
			addEcosystem("Python")

			arrayPattern := regexp.MustCompile(`(?ms)^\s*dependencies\s*=\s*\[(.*?)\]`)
			quotedPattern := regexp.MustCompile(`["']([^"']+)["']`)

			if match := arrayPattern.FindStringSubmatch(content); len(match) > 1 {
				for _, dependency := range quotedPattern.FindAllStringSubmatch(match[1], -1) {
					if len(dependency) > 1 {
						addPythonRequirement(dependency[1], "production", "pyproject.toml")
					}
				}
			}

			section := ""
			scanner := bufio.NewScanner(strings.NewReader(content))
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())

				if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
					section = strings.TrimSpace(strings.Trim(line, "[]"))
					continue
				}

				if section != "tool.poetry.dependencies" && section != "tool.poetry.dev-dependencies" {
					continue
				}

				fields := strings.SplitN(line, "=", 2)
				if len(fields) != 2 {
					continue
				}

				name := strings.TrimSpace(fields[0])
				if name == "python" || name == "" {
					continue
				}

				version := strings.TrimSpace(fields[1])
				if match := quotedPattern.FindStringSubmatch(version); len(match) > 1 {
					version = match[1]
				}

				scope := "production"
				if section == "tool.poetry.dev-dependencies" {
					scope = "development"
				}

				addDependency(name, version, scope, "pyproject.toml")
			}
		}
	}

	var composer struct {
		Require    map[string]string `json:"require"`
		RequireDev map[string]string `json:"require-dev"`
	}

	if readJSON("composer.json", &composer) {
		profile.ManifestCount++
		addEcosystem("PHP")

		for name, version := range composer.Require {
			if name != "php" {
				addDependency(name, version, "production", "composer.json")
			}
		}
		for name, version := range composer.RequireDev {
			addDependency(name, version, "development", "composer.json")
		}
	}

	sort.Strings(profile.Ecosystems)

	for _, dependency := range dependencies {
		profile.Dependencies = append(profile.Dependencies, dependency)
	}

	sort.Slice(profile.Dependencies, func(i, j int) bool {
		left, right := profile.Dependencies[i], profile.Dependencies[j]
		if left.Source != right.Source {
			return left.Source < right.Source
		}
		return strings.ToLower(left.Name) < strings.ToLower(right.Name)
	})

	if len(profile.Dependencies) > 100 {
		profile.Dependencies = profile.Dependencies[:100]
	}

	profile.DependencyCount = len(profile.Dependencies)
	profile.LogoDataURL, profile.LogoPath = findProjectLogo(root)
	profile.DetectedServices = detectProjectServices(root)
	return profile
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func findProjectLogo(root string) (string, string) {
	directories := []string{
		"",
		"assets",
		"public",
		"docs",
		".github",
		"src",
		filepath.Join("src", "assets"),
	}

	names := []string{
		"logo.png", "logo.webp", "logo.jpg", "logo.jpeg", "logo.svg",
		"icon.png", "icon.webp", "icon.jpg", "icon.jpeg", "icon.svg",
		"favicon.png", "favicon.ico",
	}

	for _, directory := range directories {
		for _, name := range names {
			relative := filepath.Join(directory, name)
			path := filepath.Join(root, relative)

			if !fileExists(path) {
				continue
			}

			dataURL, ok := safeProjectLogo(path)
			if ok {
				return dataURL, filepath.ToSlash(relative)
			}
		}
	}

	return "", ""
}

func safeProjectLogo(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return "", false
	}

	extension := strings.ToLower(filepath.Ext(path))
	mime := ""

	switch extension {
	case ".png":
		mime = "image/png"
	case ".jpg", ".jpeg":
		mime = "image/jpeg"
	case ".webp":
		mime = "image/webp"
	case ".gif":
		mime = "image/gif"
	case ".ico":
		mime = "image/x-icon"
	case ".svg":
		if len(data) > 256*1024 {
			return "", false
		}

		lower := strings.ToLower(string(data))
		if !strings.Contains(lower, "<svg") {
			return "", false
		}

		for _, forbidden := range []string{
			"<script", "javascript:", "onload=", "onerror=",
			"<foreignobject", "xlink:href",
		} {
			if strings.Contains(lower, forbidden) {
				return "", false
			}
		}

		externalReference := regexp.MustCompile(
			`(?i)(?:href|src)\s*=\s*["']\s*(?:https?:)?//`,
		)
		externalCSSReference := regexp.MustCompile(
			`(?i)url\(\s*["']?\s*(?:https?:)?//`,
		)

		if externalReference.MatchString(lower) ||
			externalCSSReference.MatchString(lower) {
			return "", false
		}
		mime = "image/svg+xml"
	default:
		return "", false
	}

	if len(data) > 512*1024 {
		return "", false
	}

	encoded := base64.StdEncoding.EncodeToString(data)
	return "data:" + mime + ";base64," + encoded, true
}
