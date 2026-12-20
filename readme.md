# helpwanted

Simple CLI tool that renders a list of GitHub issues labelled `help wanted`.

For unauthenticated requests, the rate limit allows you to make up to 10 requests per minute. If you provide a `--access-token` you can make up to 30 requests per minute.

Read more about the GitHub API [here](https://developer.github.com/v3/search/).

## Installation

With Go modules enabled:

```
go install github.com/frozzare/helpwanted@latest
```

Or build from source:

```
git clone https://github.com/frozzare/helpwanted
cd helpwanted
go build -o helpwanted .
```

## Usage

```
helpwanted [flags]
```

| Flag | Default | Description |
| --- | --- | --- |
| `--access-token` | (empty) | Personal GitHub access token (optional, raises the rate limit). |
| `--labels` | `help wanted` | Comma separated list of labels. |
| `--lang` | (empty) | Comma separated list of languages repositories should be written in. |
| `--order` | `desc` | Sort order when `--sort` is provided: `asc` or `desc`. |
| `--page` | `1` | Page of results to fetch. |
| `--per-page` | `30` | Number of items per page. |
| `--sort` | (empty) | Sort field: `comments`, `created` or `updated`. |

### Examples

Search for Go issues labelled `help wanted`:

```
helpwanted --lang go --sort updated --order desc
```

Search for multiple labels with an access token:

```
helpwanted --access-token "$GITHUB_TOKEN" --labels "help wanted,good first issue"
```

## Development

The project uses Go modules. Run the test suite with:

```
go test ./...
```

## License

MIT © [Fredrik Forsmo](https://github.com/frozzare)
