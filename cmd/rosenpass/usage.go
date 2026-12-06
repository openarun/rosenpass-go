package main

const usageText = `Rosenpass: post-quantum-secure key exchange for WireGuard

Usage: rosenpass [OPTIONS] [COMMAND]

Commands:
  exchange-config  Start Rosenpass key exchanges based on a configuration file
  exchange         Start Rosenpass key exchanges based on command line arguments
  gen-config       Generate a demo config file for Rosenpass
  gen-keys         Generate secret & public key for Rosenpass
  validate         Validate a configuration file
  help             Print this message

Options:
      --log-level <LOG_LEVEL>  Lowest log level to show [off, error, warn, info, debug, trace]
  -v, --verbose                Show verbose log output - sets log level to "info"
  -q, --quiet                  Show no log output - sets log level to "warn"
      --api-listen-path <API_LISTEN_PATH>
                               Create a unix socket at this path and listen for API connections on it (repeatable, unix only)
      --api-listen-fd <API_LISTEN_FD>
                               File descriptor of an already bound and listening unix socket for the API (repeatable)
      --api-stream-fd <API_STREAM_FD>
                               File descriptor of an already connected unix socket for the API (repeatable)
      --psk-broker-path <PSK_BROKER_PATH>
                               Path of the wireguard_psk broker socket to connect to
      --psk-broker-fd <PSK_BROKER_FD>
                               File descriptor of the wireguard_psk broker socket to connect to
  -p, --psk-broker-spawn       Spawn a PSK broker locally using a socket pair
  -h, --help                   Print help
  -V, --version                Print version
`

const exchangeConfigHelp = `Start Rosenpass key exchanges based on a configuration file

This will parse the configuration file and perform key exchanges with the
specified peers. If a peer's endpoint is specified, this Rosenpass instance
will try to initiate a key exchange with the peer; otherwise, only initiation
attempts from other peers will be responded to.

Usage: rosenpass exchange-config <CONFIG_FILE>
`

const exchangeHelp = `Start Rosenpass key exchanges based on command line arguments

The configuration is read from the command line. The ` + "`peer`" + ` token always
separates multiple peers, e.g., if the token ` + "`peer`" + ` appears in the
WIREGUARD_EXTRA_ARGS, it is not put into the WireGuard arguments but instead a
new peer is created.

Usage: rosenpass exchange [OPTIONS] <OWN_CONFIG> [PEERS]...

Arguments:
  <OWN_CONFIG>  public-key <PATH> secret-key <PATH> [listen <ADDR>:<PORT>]... [verbose]
  [PEERS]...    peer public-key <PATH> [ENDPOINT] [PSK] [OUTFILE] [WG]

                ENDPOINT := endpoint <HOST/IP>:<PORT>
                PSK := preshared-key <PATH>
                OUTFILE := outfile <PATH>
                WG := wireguard <WIREGUARD_DEV> <WIREGUARD_PEER> [WIREGUARD_EXTRA_ARGS]...

Options:
  -c, --config-file <CONFIG_FILE>  Save the parsed configuration to a file before starting the daemon
`

const genConfigHelp = `Generate a demo config file for Rosenpass

The generated config file will contain a single peer and all common options.

Usage: rosenpass gen-config [OPTIONS] <CONFIG_FILE>

Options:
  -f, --force  Forcefully overwrite existing config file
`

const genKeysHelp = `Generate secret & public key for Rosenpass

Generates secret & public key to their destination. If a config file is
provided then the key file destination is taken from there, otherwise the
destination is taken from the CLI arguments.

Usage: rosenpass gen-keys [OPTIONS] [CONFIG_FILE]

Options:
  -p, --public-key <PUBLIC_KEY>  Where to write public key to
  -s, --secret-key <SECRET_KEY>  Where to write secret key to
  -f, --force                    Forcefully overwrite public- & secret-key file
`

const validateHelp = `Validate a configuration file

This command will validate the configuration file and print any errors it
finds. If the configuration file is valid, it will print a success. Defined
secret & public keys are checked for existence and validity.

Usage: rosenpass validate [CONFIG_FILES]...
`
