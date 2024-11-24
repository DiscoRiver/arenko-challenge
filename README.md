# Arenko Challenge

This tool pulls data on grid carbon intensity from https://carbon-intensity.github.io/api-definitions/#carbon-intensity-api-v2-0-0 and translates the intensity into a value used to determine the charge/discharge of a battery from/to the grid.

You can view the software requirements doc in `./docs/requirements.md`.

# Quickstart

If you do not want to install taskfile, outlined below, you can simply run `./scripts/run_raw.sh` and the service should start with defaults. Requires only `docker`, and `docker-compose`.

If you have taskfile installed, you can see the generated documentation for this in `./docs/taskfile.md`

# Setup

I recommend using go-task with `brew install go-task`, but it is not required as per the quickstart guide.

See taskfile documentation: https://taskfile.dev/installation/

Run `task prepare` for first setup.

# Build and Run

Run `task run` to run the service in Docker, and write logs to stdout.

Note: Requires `docker`, and `docker-compose`.

# Configuration

After running `task prepare`, update the `.env` file to just alternate config. Useful if you want to test different intervals for fetching carbon intensity.

# Considerations

## In-memory state vs message bus
I decided to keep the state in-memory for simplicity. I didn't have enough time to write a redis integration to a standard I'd be happy presenting.

I would assume that this microservice, in production, would be interpreting messages from a queue, and I would want to subscribe this service to relevant topics, naturally.

## Lack of resopitory/store layer
In production I would want to implement a repo/store layer to better manage actions for batteries.

## Core business logic
There is a lack of integration to a "core", and business logic can be better defined. I implemented core to showcase a basic example for you, but it's unused.

Given more time, I would implement core methods that encapsulate business logic, which would allow us to implement a...

## Delivery layer

I would also want to add a delivery layer to provide a HTTP API and other interfaces to the core business logic.

## Additional configuration
I could expand the config to inculde additional options, most immediately, logger config such as levels, or specific brand/model configs for batteries.

## Why didn't you use the Battery mocks
It was unclear whether you wanted to actually "mock" the battery, or if "mock" was just to refer to the fake nature of the battery. I decided to implement the easiest solution (no mock), but I did include infra/inframocks, which is auto-generated using mockery, to give you an idea how that might look. Honestly, I'm not too familiar with mocking, and I find it a bit annoying to work with.
