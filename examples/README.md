# Examples

Three small scenarios, each running programs in different languages, to show in
`silo mon` or `silo serve`.

## Run

From the project root, build once, then start a dashboard in one terminal:

```bash
CGO_ENABLED=0 go build -o silo ./silo-core
./silo mon          # or: ./silo serve
```

and an example in another:

```bash
bash examples/web-shop/run.sh
bash examples/data-pipeline/run.sh
bash examples/chaos-lab/run.sh
bash examples/run-all.sh          # all three together
```

Each script prints `ok` or `FAIL` for every container as it ends.

## What you will see

| Example | Program | Ends at | How | Colour |
|---|---|---|---|---|
| web-shop | Python report | 20s | clean exit | green |
| web-shop | Ruby payment worker | 35s | error exit | blue |
| web-shop | Node.js server | when you kill it | manual kill | red |
| data-pipeline | Go cruncher (`--cpus 2`) | 45s | clean exit | green |
| data-pipeline | Python loader | about 55s | out of memory | orange |
| data-pipeline | Shell watcher | 70s | time limit | yellow |
| chaos-lab | Go spawner | about 25s | process limit | teal |
| chaos-lab | Node.js crasher | 40s | signal | pink |
| chaos-lab | Ruby (missing image) | 60s | setup failure | purple |

If nobody kills the Node.js server, it stops at its 120 second time limit.

## Needs

- Go on the host, to build the two Go programs (static, no C compiler needed).
- The `alpine`, `python`, `node` and `ruby` images. Silo downloads any that are
  missing on first use.
