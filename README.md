# Water Runway

Simulate a cooling-water tank with daily delivery limits and overflow.

**Go 1.22+** · Standard library · Reservoir simulation

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a missed refill. To try your own data, send one JSON object to standard input.

```json
{"capacity":100,"initial":80,"days":[[50,60],[0,55]]}
```

The result is written to standard output.

```json
{"day":2,"short":15,"left":0}
```

## How it works

Each day is a pair of incoming and required litres. Refill to at most capacity before meeting demand. Return the first unmet day, shortfall and remaining litres. Day zero means all demand was met. This model has no evaporation or emergency reserve.

Read [the implementation](runway.go) and [the test cases](runway_test.go) together. The tests also cover a full tank and a negative flow. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Test how a delayed delivery affects the first shortfall.
