<p align="center">
  <img src="./branding/banner.png" width="550"/>
</p>

Drive is the MILLITOP file, meeting and office suite: your files in a clean web interface, Word/Excel/PowerPoint editing, video meetings, a calendar, and Mavae's Study classroom. It is served at `files.millitop.net` and `drive.millitop.net` (both reach the same app) and signs people in through Supabase single sign-on.

Drive started from the open-source [File Browser](https://github.com/filebrowser/filebrowser) project (Apache License 2.0). That upstream project is no longer maintained, so this repository is maintained on its own.

## Security

Published advisories are listed under [security advisories](https://github.com/filebrowser/filebrowser/security/advisories),
and reporting instructions are in [SECURITY.md](SECURITY.md). Two known issue classes
remain unaddressed and will not be fixed:

- **Command execution, runner, and hooks.** This feature is plagued with vulnerabilities across many published advisories, and would need a full rewrite to be made safe. It is disabled by default; if you re-enable it with `--disable-exec=false`, treat the ability to run commands as equivalent to shell access on the host. Background: [#5199](https://github.com/filebrowser/filebrowser/issues/5199).
- **Session and JWT handling.** Sessions are self-contained JWTs rather than server-side identifiers, so they cannot be revoked, which means that logout, password changes, and renewal leave previously issued tokens valid until they expire, and the same refresh token can be redeemed repeatedly. Assume a leaked token is valid until expiry. Background: [#5216](https://github.com/filebrowser/filebrowser/issues/5216).

Because the upstream project is unmaintained, treat Drive's file server with the same care:

- **Do not expose it directly to the internet.** Put it behind a reverse proxy that terminates TLS and performs its own authentication.
- **Keep the command runner disabled.** It is off by default, so leave it off. See [#5199](https://github.com/filebrowser/filebrowser/issues/5199) and [`docs/command-execution.md`](docs/command-execution.md).
- **Run it unprivileged, inside a container**, with only the directory you intend to serve mounted into it.

## What Drive adds

Drive adds a modern cloud-drive interface, personal share links (`/share/your-name`), Starred, Recent, and Shared-links views, and sign-in through Supabase (password, OAuth, or magic link). See [`docs/drive.md`](docs/drive.md) for setup.

## Documentation

Documentation on how to install, configure, and build this project lives in [`docs`](docs) in this repository.

[CONTRIBUTING.md](CONTRIBUTING.md) documents how to build and develop the project, which remains useful to anyone forking it.

## License

[Apache License 2.0](LICENSE) © File Browser Contributors (upstream) and MILLITOP
