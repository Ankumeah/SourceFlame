# SourceFlame

![Horrible looking logo](logo.png)

SourceFlame is a minimal [git server](https://tms-outsource.com/blog/posts/what-is-a-remote-repository/) written in [Golong](https://go.dev)

## What it handles
- User management
- Remote git repository (over HTTP)
- Small web UI
- PRs (unfinished)

> [!NOTE]
> This is a rewrite of [SourceFlameBackend](https://github.com/Ankumeah/SourceFlameBackend).
After looking back at it, it swayed too much from its goal of minimalism and I
decided to do a from scratch rewrite with all my new knowledge of softwear in hopes
of better design decisions

## Lastest release
[v0.2.0](https://github.com/Ankumeah/SourceFlame/releases/tag/v0.2.0)

## How to run
> [!NOTE]
> Make sure to check and edit `env.example` to your use

> [!NOTE]
> Pre build docker images are build to latest tag, not commit
```sh
docker pull sourceflame

docker run \
  --name sf \
  --env-file env.example \
  --volume ./data/db/:/opt/sf/build/db/ \
  --volume ./data/repos/:/opt/sf/build/repos/ \
  sourceflame
```

or

```sh
go build -o build/sf -ldflags='-s -w' .

export $(cat env.example)
mkdir -p build/repos

./build/sf
```

or

```sh
docker build -t sf .

docker run \
  --name sf \
  --env-file env.example \
  --volume ./data/db/:/opt/sf/build/db/ \
  --volume ./data/repos/:/opt/sf/build/repos/ \
  sf
```

## How to use
- Take a look at `test.d/README.md` and you should get the general idea
- There is an informal spec at `routes.md` as well as a formal `openapi.yaml`
> [!WARNING]
> The formal spec is only updated (with AI) before every major release, look at the informal
spec to be up to date with git

## Horrible logo, who made it?
Me! [lapse](https://lapse.hackclub.com/timelapse/fb8y682cSVuR)

## I want to contribute
Sure go ahead, but follow these rules

- use commit prefixes
- have a fun commit body (optional)
- AI assisted is allowed, slop written isent
