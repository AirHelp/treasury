package client

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/AirHelp/treasury/utils"
)

// shellVarNameRegex matches names that are valid POSIX shell variable names.
var shellVarNameRegex = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Export returns secrets in given format.
// It should be provided in singleKeyExportFormat
// e.g.: singleKeyExportFormat = "export %s='%s'\n"
func (c *Client) Export(key, singleKeyExportFormat string, appendMap map[string]string) (string, error) {
	return c.export(key, appendMap, func(name, value string) (string, error) {
		return fmt.Sprintf(singleKeyExportFormat, name, value), nil
	})
}

// ExportShell returns secrets as `export NAME='VALUE'` lines that are safe
// to be evaluated by a POSIX shell (e.g. `eval "$(treasury export ...)"`).
// Values are single-quoted with embedded `'` escaped, and key names that are
// not valid shell variable names are rejected.
func (c *Client) ExportShell(key string) (string, error) {
	return c.export(key, map[string]string{}, shellExportLine)
}

func shellExportLine(name, value string) (string, error) {
	if !shellVarNameRegex.MatchString(name) {
		return "", fmt.Errorf("key name %q is not a valid shell variable name", name)
	}
	return fmt.Sprintf("export %s=%s\n", name, ShellQuote(value)), nil
}

// ShellQuote wraps s in single quotes so that a POSIX shell treats it
// as a single literal word. Each embedded single quote is replaced with
// the sequence: quote, backslash, quote, quote.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func (c *Client) export(key string, appendMap map[string]string, format func(name, value string) (string, error)) (string, error) {
	var secrets []*Secret
	var err error
	// if we get valid prefix we use ReadGroup method
	// else we have 1 key only and we use Read method
	if validPrefix(key) {
		secrets, err = c.ReadGroup(key)
		if err != nil {
			return "", err
		}
	} else {
		secret, err := c.Read(key)
		if err != nil {
			return "", err
		}
		secrets = append(secrets, secret)
	}
	sortedKeys := make([]string, 0, len(secrets))
	keySecretMap := make(map[string]*Secret, len(secrets))
	for _, secret := range secrets {
		sortedKeys = append(sortedKeys, secret.Key)
		keySecretMap[secret.Key] = secret
	}

	sort.Strings(sortedKeys)
	var buffer bytes.Buffer
	for _, key := range sortedKeys {
		secret := keySecretMap[key]
		secret.Value = fmt.Sprintf("%s%s", secret.Value, appendMap[filepath.Base(secret.Key)])
		line, err := format(filepath.Base(secret.Key), secret.Value)
		if err != nil {
			return "", err
		}
		buffer.WriteString(line)
	}
	return buffer.String(), nil
}

func (c *Client) ExportToTemplate(key string, appendMap map[string]string) (string, error) {
	return c.Export(key, "%s=%s\n", appendMap)
}

// validPrefix returns true if correct Prefix is given as an input
// e.g.: test/key/ is an correct prefix
// test/key/var is a full key path not a prefix
func validPrefix(input string) bool {
	err := utils.ValidateInputKey(input)
	return err != nil
}

// ExportMap returns map of Key=Value secrets (Key is without full path)
func (c *Client) ExportMap(key string) (map[string]string, error) {
	results := make(map[string]string)
	secrets, err := c.ReadGroup(key)
	if err != nil {
		return results, err
	}
	for _, secret := range secrets {
		splitKey := strings.Split(secret.Key, "/")
		results[splitKey[2]] = secret.Value
	}
	return results, nil
}
