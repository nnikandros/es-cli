# Elasticsearch CLI

A cli tool to interact with elasticsearch indices and perform elasticsearch operations. This project grew out of the necessities of my work to interact with elasticsearch. Mostly we try to follow the Elasticsearch API as documented in [Elasticsearch API](https://www.elastic.co/docs/api/doc/elasticsearch/) If you like to compile it, you would need the serde git repo in the same dir as the es-cli and preferably use a Go workspace. If you don't want to compile it, you will have to wait for a release of the binary.

Disclaimer: This project is WIP

## Working Assumptions

Currently the configuration assumes that the elasticsearch cluster is hosted on premise. Future versions could change that.

### Configuration

The connection is configured with environment variables:

- `ES_HOSTS`: the elasticsearch address, or several addresses separated by commas.
- `ES_API_KEY`: the API key used to authenticate.
- `ES_CERT_PATH` (optional): path to the CA certificate used to verify the cluster.

## Subcommands

Currently the `es` command has a few subcommands. Some subcomannds have their own subcommand and most of subcommands has it's own flags.
The current subcommands are:

- index. Reads the index names from stdin and has flags `--mappings` (`-m`), `--settings` (`-s`) and `--ping` (`-p`). Has further subcommands:

  - create, create an index with specified mappings and settings
  - delete, deletes the indices read from stdin
  - list, list the names of all indices in the cluster (`--all` to include hidden ones)

- info. Has further subcommands:

  - cluster (`--settings`, `--stats`, `--ping`)
  - nodes (`--stats`, `--usage`)
  - index (`--all`)

- search. Doing search against indices. It has no subcommands but there are many flag options.
- aggregate. Terms aggregation on a field (`--field`, `--buckets`).
- migrate. Has further subcommands

  - clone (`--source`, `--target`)
  - reindex (`--source`, `--target`, `--wait`)

- tasks (`--watch`, `--cancel`)

### Usage of Subcommands and Examples of flags

Below you can find some commands. For displaying the commands we will assume that the binary is in directory in the PATH of your user.

- Display helpful message: `es --help` or just `es`
- Retrieve an index's mappings:

  ```bash
  echo "<index>" | es index --mappings
  ```

  or in shorthand notation

  ```bash
  echo "<index>" | es index -m
  ```

- Create an index with provided settings and mappings. Usually I store the settings and mappings in a directory as json files, for example for the index <some-index> I have

  ```bash
  /elasticsearch/indices/some-index/mappings.json
  /elasticsearch/indices/some-index/settings.json
  ```

  To create an index we use the flag --path (-p) with the path of the directory

  ```bash
  es index create <new-index> --path /elasticsearch/indices/some-index
  ```

  Alternatively we could have also a single json file with keys "mappings" and "settings". Then we can do

  ```bash
  es index create <new-index> --path /elasticsearch/indices/some-index.json
  ```

  The index name argument is optional: if it is omitted, the name of the directory or of the file (without extension) is used.

- Delete an index (names come from stdin)

  ```bash
  echo "<index>" | es index delete
  ```

- Doing simple searches on a single index, on multiple indices or using a wildcard

  ```bash
  echo "<index>" | es search
  echo "<index-*>" | es search
  ```

- Doing search and retrieve only particular fields

  ```bash
  echo "<index>" | es search --fields=field1,field2
  ```

  Add `--tab` to display the retrieved fields as a table.

- Search by Elasticsearch document `_id` (one id is a term search, several ids a terms search)

  ```bash
  echo "<index>" | es search --id=id1,id2
  ```

- Search with a filter built from the field flags defined in `es_fields.yaml` (for example `--LEVEL`, `--APP_NAME`)

  ```bash
  echo "<index>" | es search --filter --LEVEL=ERROR --APP_NAME=my-app
  ```

  `--id` and `--filter` cannot be used together. The command fails if both are given.

- Sort and order results. `--sort-by` takes a date field (as defined in `es_fields.yaml`) and returns the newest first. `--reverse` shows the newest at the bottom, and `--size` (`-s`, default 10, maximum 10000) sets the number of hits.

  ```bash
  echo "<index>" | es search --sort-by=TIMESTAMP --reverse --size 50
  ```

## Tests

```bash
go test ./...
```

To add more examples
