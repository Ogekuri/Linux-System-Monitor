package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type parameter struct {
	name, description, def string
	choices                []string
}

type section struct {
	name, description string
	params            []parameter
}

const checkSection = "version_check"
const disableCheck = "disable-version-check"

// @satisfies DES-010 REQ-042
var schema = []section{{
	name: checkSection, description: "Online version check executed before argument parsing.",
	params: []parameter{{
		name: disableCheck, description: "Disable the automatic online version check executed before argument parsing; --ver and --version stay active.",
		def: "no", choices: []string{"no", "yes"},
	}},
}}

type object = map[string]any

// @brief Encode one JSON value without HTML escaping.
// @satisfies REQ-016
func compact(v any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	// All callers pass parsed JSON or schema values.
	_ = enc.Encode(v)
	return strings.TrimSuffix(buf.String(), "\n")
}

// @brief Name the JSON type in a validation error.
// @satisfies REQ-023
func jsonType(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	default:
		return "object"
	}
}

// @brief List valid configuration sections in schema order.
// @satisfies DES-010
func sectionNames() []string {
	var names []string
	for _, s := range schema {
		names = append(names, s.name)
	}
	return names
}

// @brief List valid parameter names for a section.
// @satisfies DES-010
func (s section) names() []string {
	var names []string
	for _, p := range s.params {
		names = append(names, p.name)
	}
	return names
}

// @brief List unexpected JSON keys in lexical order.
// @satisfies REQ-053
func unknown(obj object, valid []string) string {
	var extra []string
	for k := range obj {
		if !slices.Contains(valid, k) {
			extra = append(extra, k)
		}
	}
	if len(extra) == 0 {
		return ""
	}
	slices.Sort(extra)
	return "['" + strings.Join(extra, "', '") + "']"
}

// @brief Reject unknown members and invalid selection values.
// @satisfies REQ-053
func validate(root object) error {
	if extra := unknown(root, sectionNames()); extra != "" {
		return fmt.Errorf("configuration sections mismatch; unknown sections: %s", extra)
	}
	for _, s := range schema {
		val, exists := root[s.name]
		if !exists {
			continue
		}
		branch, ok := val.(object)
		if !ok {
			return fmt.Errorf("section %s must be a JSON object; got %s", s.name, jsonType(val))
		}
		if extra := unknown(branch, s.names()); extra != "" {
			return fmt.Errorf("section %s parameters mismatch; unknown: %s", s.name, extra)
		}
		for _, p := range s.params {
			if value, present := branch[p.name]; present {
				str, ok := value.(string)
				if !ok || !slices.Contains(p.choices, str) {
					return fmt.Errorf("invalid value for %s:%s: %s; allowed values: %s", s.name, p.name, compact(value), strings.Join(p.choices, ", "))
				}
			}
		}
	}
	return nil
}

// @brief Remove default-valued parameters and empty sections.
// @satisfies REQ-049 REQ-050 REQ-051 DES-101
func prune(root object) {
	for _, s := range schema {
		if branch, ok := root[s.name].(object); ok {
			for _, p := range s.params {
				if branch[p.name] == p.def {
					delete(branch, p.name)
				}
			}
			if len(branch) == 0 {
				delete(root, s.name)
			}
		}
	}
}

// @brief Resolve stored overrides against schema defaults.
// @satisfies REQ-016 REQ-053
func (s section) effective(root object) object {
	branch, _ := root[s.name].(object)
	values := object{}
	for _, p := range s.params {
		value, ok := branch[p.name].(string)
		if !ok {
			value = p.def
		}
		values[p.name] = value
	}
	return values
}

// @brief Resolve a colon-separated section or parameter path.
// @satisfies REQ-022 DES-058
func resolve(path string) (*section, *parameter, error) {
	if path == "" {
		return nil, nil, fmt.Errorf("configuration path must not be empty")
	}
	parts := strings.Split(path, ":")
	if slices.Contains(parts, "") {
		return nil, nil, fmt.Errorf("invalid configuration path '%s': empty path token", path)
	}
	names := sectionNames()
	i := slices.Index(names, parts[0])
	if i < 0 {
		return nil, nil, fmt.Errorf("unknown configuration section '%s' in path '%s'; valid sections: %s", parts[0], path, strings.Join(names, ", "))
	}
	s := &schema[i]
	switch len(parts) {
	case 1:
		return s, nil, nil
	case 2:
		j := slices.Index(s.names(), parts[1])
		if j < 0 {
			return nil, nil, fmt.Errorf("unknown parameter '%s' in section %s; valid parameters: %s", parts[1], s.name, strings.Join(s.names(), ", "))
		}
		return s, &s.params[j], nil
	default:
		return nil, nil, fmt.Errorf("invalid configuration path '%s': the schema defines at most Section:Parameter; array, map, and index tokens are not part of this schema", path)
	}
}

// encoding/json silently replaces isolated UTF-16 surrogates. After the
// syntax check every escape is complete, including escaped backslashes.
// @brief Check paired UTF-16 escapes in syntactically valid JSON.
// @satisfies REQ-023
func validSurrogates(data []byte) bool {
	high := false
	for i := 0; i < len(data); i++ {
		if data[i] != '\\' || data[i+1] != 'u' {
			if high {
				return false
			}
			if data[i] == '\\' {
				i++
			}
			continue
		}
		code, _ := strconv.ParseUint(string(data[i+2:i+6]), 16, 16)
		if high != (code >= 0xdc00 && code <= 0xdfff) {
			return false
		}
		high = code >= 0xd800 && code <= 0xdbff
		i += 5
	}
	return !high
}

// @brief Decode a UTF-8 configuration document with an object root.
// @satisfies REQ-023
func load(path string, data []byte) (object, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("cannot read configuration file: stream did not contain valid UTF-8")
	}
	var payload any
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("invalid JSON in %s: %w", path, err)
	}
	if !validSurrogates(data) {
		return nil, fmt.Errorf("invalid JSON in %s: unpaired UTF-16 surrogate", path)
	}
	root, ok := payload.(object)
	if !ok {
		return nil, fmt.Errorf("configuration root must be a JSON object; got %s", jsonType(payload))
	}
	return root, nil
}

// @brief Read the check switch without initializing storage.
// @satisfies REQ-043 REQ-044
func checkDisabled(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	root, err := load(path, data)
	if err != nil {
		return false
	}
	branch, _ := root[checkSection].(object)
	return branch[disableCheck] == "yes"
}

// @brief Sync a temporary file before replacing the configuration.
// @satisfies DES-014 REQ-017 REQ-018
func persist(path string, root object) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, "config.json.*.tmp")
	if err != nil {
		return fmt.Errorf("cannot prepare configuration write: %w", err)
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	err = enc.Encode(root)
	if old, e := os.Stat(path); e == nil && err == nil {
		err = f.Chmod(old.Mode().Perm())
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return fmt.Errorf("cannot persist configuration: %w", err)
	}
	if d, e := os.Open(dir); e == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// @brief Create absent configuration storage as an empty object.
// @satisfies REQ-052
func bootstrap(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return persist(path, object{})
	}
	return nil
}

// @brief Generate command examples from the configuration schema.
// @satisfies REQ-023
func usage(flag string) string {
	s := schema[0]
	p := s.params[0]
	path := s.name + ":" + p.name
	switch flag {
	case "--get":
		return fmt.Sprintf("'--get %s' or '--get %s'", s.name, path)
	case "--set":
		return fmt.Sprintf("'--set %s %s' or '--set %s %s'", path, p.def, s.name, compact(s.effective(nil)))
	case "--unset":
		return fmt.Sprintf("'--unset %s' or '--unset %s'", path, s.name)
	default:
		return fmt.Sprintf("'%s' or '%s %s'", flag, flag, s.name)
	}
}

// @brief Apply a set or reset operation and validate the sparse result.
// @satisfies DES-101
func update(root object, s *section, p *parameter, values []string) error {
	branch, _ := root[s.name].(object)
	if len(values) == 0 {
		if p == nil {
			delete(root, s.name)
		} else {
			delete(branch, p.name)
		}
	} else if p == nil {
		var replacement any
		if err := json.Unmarshal([]byte(values[0]), &replacement); err != nil {
			return fmt.Errorf("value for section %s is not valid JSON: %w", s.name, err)
		}
		root[s.name] = replacement
	} else {
		if !slices.Contains(p.choices, values[0]) {
			return fmt.Errorf("invalid value for %s: '%s'; allowed values: %s", p.name, values[0], strings.Join(p.choices, ", "))
		}
		if branch == nil {
			branch = object{}
			root[s.name] = branch
		}
		branch[p.name] = values[0]
	}
	prune(root)
	return validate(root)
}

// @brief Validate command arity and execute one configuration handler.
// @satisfies REQ-016 REQ-017 REQ-018 REQ-019 REQ-020 REQ-021 REQ-023
func configure(path, flag string, args []string, out io.Writer) error {
	display := flag == "--print" || flag == "--info"
	count := map[string]int{"--get": 1, "--set": 2, "--unset": 1}
	if display && len(args) > 1 || !display && len(args) != count[flag] {
		want := fmt.Sprintf("exactly %d", count[flag])
		if display {
			want = "0 or 1"
		}
		return fmt.Errorf("%s expects %s operand(s); usage examples: %s", flag, want, usage(flag))
	}
	if err := bootstrap(path); err != nil {
		return fmt.Errorf("cannot initialize configuration: %w", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("cannot read configuration file: %w", err)
	}
	if flag == "--print-raw" {
		_, err = out.Write(data)
		return err
	}
	root, err := load(path, data)
	if err != nil {
		return err
	}
	if !display {
		if err = validate(root); err != nil {
			return err
		}
	}
	var s *section
	var p *parameter
	if len(args) > 0 {
		s, p, err = resolve(args[0])
		if err != nil {
			return err
		}
	}
	switch flag {
	case "--print", "--info":
		_, err = fmt.Fprint(out, render(root, s, p, flag == "--info"))
	case "--get":
		values := s.effective(root)
		if p != nil {
			_, err = fmt.Fprintln(out, compact(values[p.name]))
		} else {
			var fields []string
			for _, param := range s.params {
				fields = append(fields, compact(param.name)+": "+compact(values[param.name]))
			}
			_, err = fmt.Fprintf(out, "{%s}\n", strings.Join(fields, ", "))
		}
	default:
		if err = update(root, s, p, args[1:]); err == nil {
			err = persist(path, root)
		}
	}
	return err
}
