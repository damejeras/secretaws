package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"text/template"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "reading stdin: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx, config.WithEC2IMDSRegion())
	if err != nil {
		fmt.Fprintf(os.Stderr, "loading aws config: %v\n", err)
		os.Exit(1)
	}
	client := secretsmanager.NewFromConfig(cfg)
	cache := make(map[string]string)

	funcMap := template.FuncMap{
		"secret": func(arn string, selector ...string) (string, error) {
			val, ok := cache[arn]
			if !ok {
				out, err := client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
					SecretId: &arn,
				})
				if err != nil {
					return "", fmt.Errorf("fetching %s: %w", arn, err)
				}
				val = *out.SecretString
				cache[arn] = val
			}

			if len(selector) == 0 {
				return val, nil
			}

			var obj any
			if err := json.Unmarshal([]byte(val), &obj); err != nil {
				return "", fmt.Errorf("parsing json for %s: %w", arn, err)
			}
			for _, key := range strings.Split(selector[0], ".") {
				m, ok := obj.(map[string]any)
				if !ok {
					return "", fmt.Errorf("key %q: not an object in %s", key, arn)
				}
				obj, ok = m[key]
				if !ok {
					return "", fmt.Errorf("key %q not found in %s", selector[0], arn)
				}
			}
			return fmt.Sprint(obj), nil
		},
	}

	tmpl, err := template.New("stdin").Funcs(funcMap).Parse(string(input))
	if err != nil {
		fmt.Fprintf(os.Stderr, "parsing template: %v\n", err)
		os.Exit(1)
	}

	if err := tmpl.Execute(os.Stdout, nil); err != nil {
		fmt.Fprintf(os.Stderr, "executing template: %v\n", err)
		os.Exit(1)
	}
}
