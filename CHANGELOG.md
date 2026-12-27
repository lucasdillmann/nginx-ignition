# CHANGELOG

## 2.53.1

- Fix for a path validation vulnerability that allowed user-supplied filesystem paths to overlap nginx ignition's
  internal configuration and data directories (thanks @ria-labs-security
  [for the report](https://github.com/lucasdillmann/nginx-ignition/security/advisories/GHSA-xq6c-h6h9-qm6j)!)
  - File paths in caches, hosts, settings, streams, certificates, integrations and VPNs are now validated and can no
    longer be relative, contain control characters, variables, or equal, contain or be inside nginx ignition's 
    configuration and data directories.
- Other minor improvements

## 2.53.0

- Upgrade of the nginx version from 1.31.10 to 1.31.11 (mainline) on the official Docker image
- Added support for 23 new DNS providers for Let's Encrypt certificates: Cloud.ru Evolution, Com Laude,
  Contabo, Domain Chief, Domain.MR, DonDominio/MrDomain, EdgeCDN-X, G-Hosting, G-Hosting Serbia, Gyro,
  Muumuu Domain, NameOcean, Nanelo, NodeRings, Noris Network, Regnames, Regtons, Shellrent v3, Site.eu,
  Station, Subreg, TLDS.Africa and Total Uptime
- New rate limits section to create reusable zones and apply one or more per host and/or per route
  - Each zone has a name, on/off switch, dry run mode, no delay, log level, tracking mode, rate (per second
    or per minute, default 10/s), burst size, memory size and rejection status (default 429 - too many requests)
- Host form now handles referenced resources the user cannot read (such as an access list, cache, rate limit,
  certificate, VPN or integration) more gracefully, keeping the existing reference instead of blocking the page
- Other minor fixes and improvements

## 2.52.0

- Upgrade of the nginx version from 1.31.9 to 1.31.10 (mainline) on the official Docker image
- Certificate issuance and renewal now show live progress (thanks @y2526 for 
  [the feedback](https://github.com/lucasdillmann/nginx-ignition/discussions/176))
  - A progress window now shows what is happening in real time while a certificate is being issued or renewed,
    including the messages from Let's Encrypt, so it is clear that the operation is still running and what it is doing.
    An optional debug view provides extra details for troubleshooting.
  - The operation can be canceled at any time. When it ends, the window shows whether it succeeded, failed, or was
    canceled.
  - Automatic renewals keep working in the background and continue to be recorded in the application logs.
- A privacy policy is now available
  - It explains that nginx ignition runs locally, collects no usage statistics or telemetry, and describes the
    optional nginx request statistics, the user-initiated third-party services and the anonymous update check.
  - It is published in the repository and included in every distribution alongside the LICENSE file.
- Active sessions are now tracked and revoked on logout, password change and user deletion (thanks @Liam-G for the
  suggestion)
  - All sessions will be invalidated on upgrade, so users will be logged out once after updating to this version.
- Login attempts are now rate-limited to protect accounts (thanks @adityasunny06help-coder for 
  [the report](https://github.com/lucasdillmann/nginx-ignition/security/advisories/GHSA-x77g-pwh2-r6mc))
  - An account is locked for 5 minutes after 5 consecutive failed password or two-factor code attempts. Locked accounts
    keep showing the usual invalid credentials error, so the lock is never revealed on the login screen.
  - Administrators can see locked users and unlock them from the users list and the user details page.
  - Logs will be emitted when a password/TOTP is invalid and/or the account is locked-out for too many failed attempts.
  - The limits can be adjusted or disabled through environment variables or the configuration properties file. See the
    [configuration properties](docs/configuration-properties.md) documentation for details.
- Fix for TOTP single-use check bypass by padding the code with whitespace (thanks @iefken
  [for the report](https://github.com/lucasdillmann/nginx-ignition/security/advisories/GHSA-wxj6-qmq2-crjj)!)
- Removed the Versio DNS provider for Let's Encrypt certificates as Versio shut down in 2024. Certificates using this
  integration must be switched to another DNS provider.
- Internal code quality improvements
- Other minor fixes and improvements

## 2.51.1

- Upgrade of the nginx version from 1.31.8 to 1.31.9 (mainline) on the official Docker image
- The MIT license text is now included in every distribution: ZIP archives, Linux packages, the Docker image and the 
  Windows installer
- Other security updates and fixes

## 2.51.0

- nginx ignition now runs natively as a Windows service, without requiring NSSM or WinSW
  - The service reports its startup and shutdown progress to the Windows Service Control Manager, including during 
    slow operations.
  - When running as a Windows service, logs are written to the Windows Event Log under the `nginx-ignition` source
    instead of stdout. The event source is registered automatically when it does not exist.
  - Running the Windows binary from a console is unchanged: it stops on Ctrl+C and keeps logging to stdout.
- Added a Windows `.exe` installer for amd64 and arm64
  - Installs the application under `C:\Program Files\nginx-ignition` and keeps configuration and data under
    `C:\ProgramData\nginx-ignition`.
  - Offers express and advanced setup modes covering nginx paths, listen address and port, SQLite or PostgreSQL,
    the service account and startup type, firewall rules and shortcuts.
  - Registers and updates the Windows service, creates firewall rules, registers the Event Log source and grants the
    service account access to the configuration and data directories.
  - Supports silent installation with command-line arguments and `/CONFIG`, and keeps configuration and data across
    upgrades.
  - The uninstaller removes the service, firewall rules and shortcuts, and asks before deleting configuration and data.
    Silent uninstalls keep data unless `/PURGE=1` is passed.
  - ZIP archives remain available. Existing ZIP installations are not imported automatically; see the migration
    instructions in `dist/windows/instructions.md`.
- GeoIP databases (used when stats are enabled) are now validated before use. When a downloaded release is corrupt,
  the last known-good cached copy is used instead, and GeoIP-based traffic statistics are automatically disabled when
  no valid copy is available, so nginx no longer fails to start because of a bad upstream release
- Other minor fixes and improvements

## 2.50.0

- The frontend assets and database migrations are now embedded in the nginx ignition binary, making it a single-binary
  deployment. Distribution archives and packages no longer include separate `frontend/` and `migrations/` directories.
  - The `NGINX_IGNITION_SERVER_FRONTEND_PATH` and `NGINX_IGNITION_DATABASE_MIGRATIONS_PATH` environment variables, as
    well as their equivalents in the configuration properties file, are no longer used and can be removed. 
  - Upgrading from this version and onwards requires replacing only the nginx ignition binary.
- Added support for 5 new DNS providers for Let's Encrypt certificates: CloudPress, GoDaddy v3, NordName, PrimeDNS and
  SelfHost.de v2
- Updated Go to 1.27.4 and CI pipeline dependencies to theirs latest versions
- Security fixes and updates
- Other minor fixes and improvements

## 2.49.0

- Upgrade of the nginx version from 1.31.6 to 1.31.8 (mainline) on the official Docker image
- Certificate files are now normalized and validated on input, supporting more private key formats and returning
  clearer errors (thanks @mghcool
  [for the report](https://github.com/lucasdillmann/nginx-ignition/issues/159))
- Let's Encrypt certificates can now use custom DNS servers for DNS-01 zone discovery and propagation checks, fixing
  failures caused by system resolvers that return incomplete responses (thanks @mghcool
  [for the report](https://github.com/lucasdillmann/nginx-ignition/issues/158))
- Fixed certificate issuance and renewal failing when they take longer than 30 seconds, causing the frontend to show
  an error even though the certificate was issued and saved successfully
- Updated Go to 1.27.3 and other internal dependencies

## 2.48.0

- The JWT secret used to sign the authentication tokens is now stored in the database and read from there on every
  boot, improving both the user sessions and the
  [API tokens](https://github.com/lucasdillmann/nginx-ignition/blob/main/docs/api-tokens.md), as they are signed with
  the same secret. Users are no longer logged out when the app restarts or when they hit a different instance, and the
  API tokens are no longer invalidated by a reboot when no custom JWT secret was in use.
  - Upgrading is transparent: if `NGINX_IGNITION_SECURITY_JWT_SECRET` was set before, keep it. Its value is stored in
    the database on the first boot after the upgrade and your current secret keeps working, so there's no need to
    change anything on your side.
  - The environment variable is now optional and only used on the first boot, to provide your own custom secret. When
    omitted, a secure random secret is generated and stored. Once the database holds a secret, the stored one is
    always used and the environment variable is ignored, with a warning logged when it differs from the stored value.
- The embedded SQLite database now waits for a lock held by another connection instead of immediately failing with a
  `database is locked` error, fixing intermittent write failures under concurrent access. The wait is 5 seconds by
  default and can be changed through the `NGINX_IGNITION_DATABASE_SQLITE_BUSY_TIMEOUT_MS` environment variable. 
  PostgreSQL is unaffected.
- New and updated screenshots, help videos and feature overview
- Added support for 4 new DNS providers for Let's Encrypt certificates: DNSMint, FENO, Myra and Webglobe
- Updated Go to 1.27.2 and other internal dependencies

## 2.47.0

- New project logo
- Users can now create and revoke their own API tokens from the account settings modal, in the new "API Tokens" tab. 
  Each token has a unique name, an optional expiration date, and can be used to authenticate against the API instead of 
  using a username and password. Permissions granted to the token are the same as the user who owns it.
  - Users will be logged out after the update from a previous version, as the access tokens issued before it are 
    no longer accepted since the claims changed slightly.
  - Operations reserved for interactive sessions can't be performed with an API token, and are answered with 
    `403 Forbidden`: managing API tokens, logging out, changing the owner's profile or password, and reading, enabling, 
    activating or disabling two-factor authentication. Reading the owner's profile with `GET /api/users/current` is 
    still allowed.
  - The new [API tokens](https://github.com/lucasdillmann/nginx-ignition/blob/main/docs/api-tokens.md)
    documentation page describes how to create, use and revoke tokens.

## 2.46.1

- Fix for a path traversal vulnerability in host VPN names that allowed a low-privilege user to leak the VPN drivers'
  generated credentials (thanks @Tan-JunWei
  [for the report](https://github.com/lucasdillmann/nginx-ignition/security/advisories/GHSA-6mg8-569f-cq25)!)
  - Note: Host VPN names must now use only lowercase letters, numbers, underscores and hyphens, start with a letter,
    and be at most 63 characters long.
- The example Docker Compose file is now clearly marked as an example, and warns about the placeholder database
  password and JWT secret values that must be replaced before deployment (thanks @28Hus
  [for the suggestion](https://github.com/lucasdillmann/nginx-ignition/issues/148))
- Other minor fixes and improvements

## 2.46.0

- Nginx configuration files are now tested against the nginx binary before being applied. When the test fails, the
  start/reload is aborted and the current configuration is kept untouched, so an invalid configuration can no longer 
  break the whole instance on reload.
- Values rendered into the nginx configuration files are now escaped, and stream addresses and access list realms are
  now validated more strictly against their expected formats, preventing nginx configuration directive injection (thanks
  @manus-use [for the report](https://github.com/lucasdillmann/nginx-ignition/security/advisories/GHSA-76f8-49cc-cf53)!)
  - Note: Stream addresses must now be a valid IP address or hostname (Unix socket paths must start with "/"), and
    access list realms can no longer contain control characters.
- New security policy
- Improvement of the internal code organization
- Code and development dependencies upgrades
- Improved CI dependency and Docker build caching
- Security fixes and improvements

## 2.45.2

- Fix for an unauthenticated denial-of-service scenario caused by processing large `Accept-Language` headers (thanks
  @kemrec [for the report](https://github.com/lucasdillmann/nginx-ignition/security/advisories/GHSA-969c-hr69-6q97)!)

## 2.45.1

- Fix for the scenario where the wrong permission could be used to validate an API request (thanks @manus-pi 
  [for the report](https://github.com/lucasdillmann/nginx-ignition/security/advisories/GHSA-xvfj-fpwj-fmx9)!)

## 2.45.0

- Host routes now support the selection of the upstream protocol (HTTP/1.0, HTTP/1.1 or gRPC), enabling proxy and
  integration routes to connect to gRPC and gRPCs upstream servers. Nginx gRPC module is included by default in
  the Ignition's official Docker image.
- Updated Go to 1.27.1 and other internal dependencies
- Security updates and fixes

## 2.44.0

- Added support for the NexDNS DNS provider for Let's Encrypt certificates
- Upgrade of the nginx version from 1.31.3 to 1.31.4 (mainline) on the official Docker image
- Security fixes and updates
- Updated Go to 1.27.0 and other internal dependencies
- Simplification of the Go backend codebase into a single root module with a cmd + internal folder layout

## 2.43.0

- Upgrade of the nginx version from 1.31.2 to 1.31.3 (mainline)
- Added support for the Openprovider DNS provider for Let's Encrypt certificates
- Security updates and fixes

## 2.42.0

- Added support for 2 new DNS providers for Let's Encrypt certificates: OpusDNS and Poweradmin
- Ability to skip DNS propagation checks while issuing a Let's Encrypt certificate
- Security updates and fixes
- Other minor fixes and improvements

## 2.41.1

- Fix for the scenario where multiple admin users could be created during the onboarding flow under a race condition
  (thanks @tikket1 [for the report](https://github.com/lucasdillmann/nginx-ignition/security/advisories/GHSA-pxcx-fv34-x9p5)!)
- Upgrade of the nginx version from 1.31.1 to 1.31.2 (mainline)
- Other minor fixes and improvements

## 2.41.0

- Home page was remade from scratch and is now an dashboard with a nginx ignition overview: nginx status and uptime,
  resource counts, expiring certificates, recent error logs, and a traffic summary. The feature tour with help videos 
  moved to a dedicated Help page, accessible from the question-mark icon in the header menu.
- Fixed the double scrollbar issue on the logs page after the UI overhaul
- Development workflow improvements
- Other minor improvements and bug fixes

## 2.40.1

- Security fixes (thanks @tonghuaroot for 
  [the report](https://github.com/lucasdillmann/nginx-ignition/security/advisories/GHSA-jr34-h97m-9hpx)!)

## 2.40.0

- Users can now update their own name and username from the account settings modal in the shell header.
- Improved Docker image build times by caching nginx module compilation in CI (BuildKit layer cache + ccache).
- Minor improvements, visual tweaks and bug fixes.

## 2.39.0

- Optimization of the Docker image to use the latest nginx mainline version while reducing its size and layers.
- Added support for 2 new DNS providers for Let's Encrypt challenges: Connbyte and Dynadot.
- Removed the StackPath DNS provider as it shut down in 2024.
- Other minor improvements and bug fixes.

## 2.38.0

- General UI improvements, including a visual overhaul and a new compact menu mode
- Other minor improvements and bug fixes

## 2.37.0

- Added support for SSL certificates managed by external tools (like Certbot) by reading the certificate, key, and 
  chain files from the filesystem.
- Updated the Let's Encrypt integration from Lego v4 to v5.0.4, adding support for 26 new DNS providers for Let's
  Encrypt challenges: Abion, Curanet, DanDomain, Dinahosting, 51DNS, DNScale, dns.la, DNS.services, EUserv, Fornex, 
  Gehirn, Gname, HostUp, Katapult, NederHost, Ngenix, omg.lol, PointDNS, Rage4, ScanNet, Tele3, Veesp, Wannafind, 
  Webnames.ru, Xinnet, and Zilore.
- Removed support for DNS challenge providers that Lego no longer ships: BrandIT, CloudXNS, DNSPod, classic IIJ DNS,
  IWantMyName, and Webnames. Certificates using these integrations must be switched to another DNS provider before they
  can renew. IIJ DNS Platform Service (IIJ DPF) remains supported.
- Updated Go to 1.26.3 and other internal dependencies.
- Other minor improvements and bug fixes.

## 2.36.1

- Minor fixes and improvements

## 2.36.0

- Improved the Code Editor for static response routes by replacing the outdated Codeium Editor with CodeMirror 6.
- Removed Codeium API Key configuration because the previous API Key option for Codeium (now Windsurf) is no longer used.
- Added support for 4 new DNS providers for Let's Encrypt challenges: Netnod, 1cloud.ru, Online.net, and UCloud.
- General UI improvements and tweaks.
- Other minor improvements and bug fixes.

## 2.35.3

- Security fixes and updates

## 2.35.2

- Security fixes and updates

## 2.35.1

- Security fixes and updates (thanks @alp1n3-dev for the report!)

## 2.35.0

- Integration routes now support HTTPS upstream servers (with the option to ignore certificate errors)
- Added support for 10 new DNS providers for Let's Encrypt challenges: Artfiles, BlueCat v2, Czechia, DDNSS, DNS Exit, 
  EuroDNS, Excedo, LeaseWeb, NameSurfer, and Todaynic
- Development pipeline and workflow improvements
- Security and other minor fixes and improvements

## 2.34.0

- NetBird VPNs are now supported alongside Tailscale, allowing you to expose any host as a peer/subdomain in your
  private networks.
- Tailscale integration has been improved and no longer requires HTTPS certificate support to be enabled on the Tailnet
  coordinator server.
- Improved initial UI page load times.
- Improved feedback on the login and onboarding pages when a field is filled out incorrectly.
- TrueNAS integration now supports the new WebSocket-based APIs. Existing integrations will continue to use the
  deprecated REST APIs, but can be migrated by editing the integration and disabling the legacy switch.
- Fixed an issue where the Stats page would break if statistics were newly enabled and no data was available yet.
- Improved Docker image configuration, which now reports which paths should be made persistent using a volume.
- Improved automatic downloads of GeoIP databases (used when stats are enabled), which could previously fail in some
  scenarios with an unexpected EOF error.
- Other minor improvements and bug fixes.

## 2.33.0

- Nginx Ignition now supports Two-Factor Authentication (2FA)
- New onboarding page, reworked for a better experience
- Performance optimizations, security updates, and other minor fixes and improvements

## 2.32.0

- Nginx Ignition now has integrated traffic statistics
  - Real-time insights into server performance
  - Metrics for request rates, response times, and bandwidth
  - Traffic breakdown by host, domain, and upstream servers
- Improvements for the multi-language support
  - Corrected the Hindi translation
  - Added French and German translations
  - Removed Western Punjabi due to Right-to-Left compatibility issues
- Dependencies and security updates
- Other minor improvements and fixes

## 2.31.2

- Minor fixes and improvements for the logs and tables

## 2.31.1

- Minor fixes and improvements for the logs and tables
- Dependencies and security updates

## 2.31.0

-   Improvements to the Logs page, including a new text viewer and search capabilities with support for viewing
  surrounding lines of a search match.
-   Improvements to Ignition's Tables
    -   Tables now support customizable settings via a new options menu. You can configure the default page size for all
      tables and/or configure the app to remember the last page size used (globally or on a per-table basis).
    -   Tables can now persist your search terms and selected page number within the same session. This allows you to
      return to the exact page and/or filtered results after viewing a row's details.
-   Other minor improvements and bug fixes.

## 2.30.0

- On host routes of the type integration, Nginx Ignition now allows the customization of the base URI on the target
  service

## 2.29.1

- Fix for the SSL certificate import feature failing when the certification chain file ends with an empty line (thanks
  @dpaessler for the [bug report](https://github.com/lucasdillmann/nginx-ignition/discussions/82))

## 2.29.0

- Nginx Ignition now supports multiple languages: Brazilian Portuguese, English, Chinese (Simplified), Hindi, Spanish,
  Vietnamese, Russian, Bengali, Japanese, and Punjabi.
  - This is currently a **beta feature**. If you find any translation issues or have suggestions for improvements,
    please feel free to [raise an issue](https://github.com/lucasdillmann/nginx-ignition/issues).
  - If you'd like to see a new language added, please [start a discussion](https://github.com/lucasdillmann/nginx-
    ignition/discussions).
- General UI/UX improvements, including an updated login screen.
- Security updates.
- Other minor improvements and bug fixes.

## 2.28.0

- Nginx Ignition is now available for Windows (amd64 and arm64). A ZIP file is available for download below; usage
  instructions are included within the archive.
- Updated the README file to be less technical and more concise.
- Added support for 19 new DNS providers for Let's Encrypt challenges: AlibabaCloud ESA, Alwaysdata, Anexia CloudDNS,
  Beget.com, 35.com, EdgeCenter, Gigahost.no, Gravity, Hostinger, Hosting.nl, Ionos Cloud, ISPConfig 3, ISPConfig 3
  DDNS, JD Cloud, Neodigit, Octenium, United Domains, Virtualname, and webnames.ca.
- Other minor improvements and bugfixes.

## 2.27.1

- Fixed an issue in the systemd service file that prevented Ignition from starting when installed via Linux packages
  (.deb, .rpm, etc; thanks [DustPhyte](https://www.reddit.com/user/DustPhyte/) for [the
  report](https://www.reddit.com/r/selfhosted/comments/1nabcy6/comment/nydk8qa/))

## 2.27.0

- Improvement of the SSL certificates UI
- Added the ability to customize the index file (e.g, index.html) when using static files host routes
- Internal code quality improvements
- Other minor improvements and bug fixes

## 2.26.0

- Native support for the nginx content caching
- Optimization of the ignition's performance and memory usage
- Other minor improvements and bug fixes

## 2.25.1

- Minor fixes and improvements for the Docker Swarm integration

## 2.25.0

- Native Docker integration now supports Swarm clusters. When Swarm mode is enabled in the integration settings,
  Ignition will look for deployed services and their host/ingress port bindings instead of the underlying containers
  (thanks @Kegelcizer for the suggestion!).
- Also in the Docker integration, Ignition now offers the option to use the container name as the identifier instead of
  the container ID. For containers managed by third-party tools or those that are constantly recreated, this option
  prevents the integration from failing to locate the container after a recreation.
- Improved application stability and consistency.
- Other minor bug fixes and improvements.

## 2.24.0

- Docker integration now shows and allows the selection of ports exposed in the container (previously limited to ports
  exposed on the host; thanks @Kegelcizer for the suggestion!)
- On the hosts list page, domain names are now links that open in a new tab (thanks @Kegelcizer for the suggestion!)
- Other minor improvements and bug fixes.

## 2.23.0

- The restriction to either use `root` or `nginx` as the nginx runtime user was removed. Now, the settings page allows
  to inform any user as the runtime user.
- Fix for the `nginx-ignition.properties` file where a wrong key was used for the nginx binary path (thanks @maslke for
  catching and [sharing the problem](https://github.com/lucasdillmann/nginx-ignition/discussions/47)!)

## 2.22.0

- The settings page was updated to include new, advanced configuration properties (such as customizable buffer sizes and
  the ability to input custom nginx configuration directives), enabling fine-tuning for specific use cases.
- Minor improvements and bug fixes.

## 2.21.0

- nginx ignition now includes health check endpoints to enable automated monitoring of application status. Refer to
  [this documentation page](https://github.com/lucasdillmann/nginx-ignition/blob/main/docs/health-checks.md) for details
  on how to configure or disable them.
- Added a new [docker-compose.yml](https://github.com/lucasdillmann/nginx-ignition/blob/main/docker-compose.yml) file
  with a suggested deployment configuration for nginx ignition alongside a PostgreSQL database with health checks
  enabled.
- Other minor improvements and bug fixes.

## 2.20.2

- Security fixes and updates

## 2.20.1

- Fix for the database backups not including the ignition's users data

## 2.20.0

- The upload of a custom SSL certificate (issued by a third-party) now allows it to be pasted as PEM-encoded text as an
  alternative to the previously available PEM file selection (thanks @Volt-hf for [the
  suggestion](https://github.com/lucasdillmann/nginx-ignition/discussions/35))
- Other minor improvements and bug fixes

## 2.19.0

- nginx ignition now has a native integration with the Tailscale (Tailnet) network, enabling a simplified way of
  exposing your hosts on your VPNs for remote access. Support for more networks are coming soon.
- Security updates and fixes
- Other minor improvements and bug fixes

## 2.18.1

- Support for multiple Docker and TrueNAS integrations/hosts (previously limited to one of each; [thanks Th3Smok3y for
  the suggestion](https://github.com/lucasdillmann/nginx-ignition/discussions/28))
- Fix for the database migrations failing when using PostgreSQL (thanks @smokey007 for the [bug
  report](https://github.com/lucasdillmann/nginx-ignition/issues/31))
- Other minor improvements and bug fixes

## 2.17.1

- Security fixes and updates

## 2.17.0

- nginx ignition can now be installed on Debian, Ubuntu, Arch Linux, Red Hat, Rocky Linux, Alpine Linux, OpenWrt, and
  other distributions using native packages (.deb, .rpm, .apk, etc.). Download links for amd64 and arm64 are available
  below.
- The nginx Stream, Lua, and JS modules are now optional. nginx ignition can detect if they are available, display a
  warning in the UI if they are not, and still start the nginx server. By making them optional, ignition can be
  installed on a wider range of Linux distributions.
- Static response routes now support large response payloads, which could previously cause the nginx server to fail to
  start.
- Other minor improvements and bug fixes.

## 2.16.0

- Added support for 153 more DNS providers for the Let's Encrypt certificate challenges, bringing the total to 157
  providers (such as AWS Route 53, Azure, Google Cloud, DigitalOcean, Vercel, cPanel, DirectAdmin, and many more)
- Other minor fixes and improvements

## 2.15.1

- nginx ignition can now be executed directly on Linux (amd64/arm64) and macOS (arm64) without Docker. ZIP files for
  download are available below (installation instructions included) with more options (like .deb, .rpm and alike) coming
  soon.
- Other minor fixes and improvements

## 2.14.0

- Improved support for streams. Now nginx ignition is able to configure domain-based routing using the SNI (Server Name
  Indication) from the TLS protocol, forwarding a request to a custom set of backing servers using the requested domain
  name as the qualifier. Support for weights and circuit breakers is also now available.
- Other minor improvements and bugfixes

## 2.13.1

- Minor fixes and improvements for the new backup and export features ([released on the 2.13.0
  version](https://github.com/lucasdillmann/nginx-ignition/releases/tag/2.13.0))

## 2.13.0

- New option to download a copy of the ignition's database, enabling simpler backups for disaster recoveries
- New option to export the nginx configuration files that the ignition generates, allowing them to be reviewed and even
  used into a standalone nginx deployment
- Minor bugfixes and improvements
- Internal project structure and code improvements

## 2.12.0

- Improvements for the static files support. Now is possible to customize if the directory listing should be enabled or
  not.
- Other minor improvements and UI tweaks

## 2.11.1

- Fix for Let's Encrypt SSL certificates not being issued when using Cloudflare DNS (where the TTL wasn't being set)

## 2.11.0

- Automatic retry of the nginx server startup in the ignition startup, improving the scenario where third-party
  dependencies (like the TrueNAS integration) are being initialized alongside ignition and may not be ready yet
- Dependencies and security updates

## 2.10.1

- Dependencies update and other minor fixes

## 2.10.0

- Improvement of the login and onboarding pages
- Fix for the log being returned with the lines in the reverse order
- Other minor fixes and improvements

## 2.9.1

- Fix for host copy action not working as expected

## 2.9.0

- User permissions and access control improvements
- Minor fixes and improvements

## 2.8.0

- New dark mode theme
- Minor fixes and improvements

## 2.7.0

- New "Directory" host route type able to serve static files with directory listing
- Minor improvements and bug fixes

## 2.6.0

- Support for nginx's streams, enabling the proxy of raw TCP, UDP and Unix sockets
- Improvement of the feedback for when a new version is available
- Minor improvements and bug fixes

## 2.5.0

- New settings option for the nginx's runtime user
- Minor improvements and bug fixes

## 2.4.2

- Dependencies and security updates

## 2.4.1

- Fix for the password reset procedure not working after the codebase migration to Golang
- Dependencies and security updates

## 2.4.0

- Better feedbacks and details when the nginx fails to start, stop or reload
- Better UI error handling
- Other minor improvements and bugfixes

## 2.3.1

- Fix for the browser caching definitions
- Security and dependencies updates
- Minor internal improvements

## 2.3.0

- UI/UX improvements

## 2.2.0

- New code editor with AI code completion (powered by Codium) for the host route's static responses and JavaScript/Lua
  source code (free with no API key required, but can be informed if you have one; check the configuration docs for more
  details)
- Improvement of the internal context management
- Improvement of the memory management settings
- Minor bugfixes and improvements

## 2.1.1

- Minor improvements of the memory management
- Fixes the scenario where a host couldn't be deleted
- Fixes the scenario where the nginx wasn't able to start when using a static response with a body that contained a
  double quote

## 2.1.0

- UI performance improvements
- Code and development dependencies upgrades
- Minor bugfixes

## 2.0.2

- Minor improvements and bugfixes

## 2.0.1

- Fixes the scenario where a host couldn't be updated if it contains any static response route with no custom headers
- Fixes the SSL certificates that couldn't be issued if the domain name contains a wildcard
- Fixes the enable/disable toggle not working in the host's list page
- Other minor improvements

## 2.0.0

Major rewrite of the application code, migrating from Kotlin to Go. This release is more an internal one that prepares
the project for its future iterations, also consuming way less memory and CPU but still keeping all of its features.

Some minor and simple breaking changes were introduced, please check [this migration
guide](https://github.com/lucasdillmann/nginx-ignition/blob/main/docs/migration-guide.md) for more details. Original
source code in Kotlin is available at [this public archive repository](https://github.com/lucasdillmann/legacy-nginx-
ignition) (or in the [git commit history](https://github.com/lucasdillmann/nginx-ignition/tree/1.7.1)).

## 1.7.1

- Minor improvements and fixes

## 1.7.0

- Option to disable a host's route without the need to remove it
- New troubleshooting documentation with instructions like how to reset a password
- Upgrade of the project's dependencies (React, Gradle and other libs/SDKs)
- General optimizations, simplifications and improvements (like the replacement of the Ktor framework by the Java's
  native HTTP server)
- Other minor improvements and bugfixes

## 1.6.0

- Support for JavaScript and Lua code as route handlers
- Other minor improvements and bugfixes

## 1.5.1

- Fix for the H2 database migrations failing while creating the access lists' new tables and constraints
- Other minor improvements and bugfixes

## 1.5.0

- Improvement of the host's routes settings with new configuration options
- Access lists for easy control of who can access what by using source IP address checks and/or username/password
  authentication
- Other minor improvements and bugfixes

## 1.4.0

- New home page, featuring a quick start guide and some useful information
- Native Docker integration
- Improvement of the login flow and feedback for when the session expires
- Better error handling and feedback through empty state pages
- Possibility to reset the settings to the default values
- Other minor improvements and bug fixes

## 1.3.0

- New settings page for the nginx server with definition for the maximum body/upload size, timeouts, server tokens, log
  level and more
- Support for automatic (scheduled) log rotation
- Support for global bindings (port listeners) with the possibility to override them in each host
- UX improvements and other minor fixes

## 1.2.0

- Support for Azure DNS, Google Cloud DNS and Cloudflare DNS as DNS challenge providers for the Let's Encrypt SSL
  certificates
- Support for TrueNAS integrations where the apps are exposed in an address other than the TrueNAS console/API
- Improvement of the application startup times
- UX improvements and other minor fixes

## 1.1.0

- Native integration with TrueNAS Scale
- Other minor improvements and bugfixes

## 1.0.0

Initial release with the initial set of features

- Multiple nginx virtual hosts, each one with its customized set of domain, routes and bindings (port listeners)
- Each host route can act as a proxy, redirection or reply with a static response
- SSL certificates (Let's Encrypt, self-signed or bring your custom one) with automatic renew (when applicable)
- Server and virtual hosts access and error logs
- Multiple users with role-based access control (RBAC)
