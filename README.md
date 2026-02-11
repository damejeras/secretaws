# secretaws

A small CLI tool that populates Go templates with values from AWS Secrets Manager. Designed for EC2 instances using instance profile credentials.

## Install

Download a binary from [Releases](https://github.com/damejeras/secretaws/releases) or build from source:

```bash
go install github.com/damejeras/secretaws@latest
```

## Usage

Pipe a template through `secretaws`:

```bash
cat config.tpl | secretaws > config.env
```

### Template syntax

Uses Go's [text/template](https://pkg.go.dev/text/template) with a `secret` function.

**Plain string secret:**

```
DB_PASSWORD={{ secret "arn:aws:secretsmanager:eu-central-1:123456789012:secret:prod/db-password" }}
```

**JSON secret with key selector:**

```
DB_PASSWORD={{ secret "arn:aws:secretsmanager:eu-central-1:123456789012:secret:prod/db" "password" }}
```

**Nested JSON with dot notation:**

```
DB_PASSWORD={{ secret "arn:aws:secretsmanager:eu-central-1:123456789012:secret:prod/config" "database.credentials.password" }}
```

## Credentials

The tool uses the default AWS SDK credential chain. On EC2 instances with an instance profile, no configuration is needed. The region is automatically detected from instance metadata (IMDS).

You can also set credentials explicitly via environment variables (`AWS_REGION`, `AWS_ACCESS_KEY_ID`, etc.) or `~/.aws/config`.
