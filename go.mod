module github.com/spagu/ssg

// Requires go1.27.5+ (six stdlib advisories govulncheck found in 1.27.4), which is what the language directive below asks for:
// 1.27.3 carries GO-2026-6859 (an HTTP/1 server crash, a MaxBytesReader header
// race in net/http), reachable from `ssg --http` and `ssg mcp --listen`. Before
// that the floor was go1.27.3: 1.27.2 carries GO-2026-6809 (crypto/x509 trusts compromised intermediates),
// reachable through every TLS connection ssg makes. Before that the floor was
// go1.27.2 (GO-2026-6599..6613), and go1.26.6, and for a reason worth keeping: earlier
// 1.26.x stdlib carries seven advisories govulncheck finds reachable from this
// code — among them GO-2026-5972 (encoding/asn1, via ssh.ParsePrivateKey in the
// SFTP deploy) and GO-2026-5026 (net/http/idna, via every outbound request).
go 1.27.5

require (
	github.com/BurntSushi/toml v1.6.0
	github.com/alecthomas/chroma/v2 v2.27.0
	github.com/aymerick/raymond v2.0.2+incompatible
	github.com/cbroglie/mustache v1.4.2
	github.com/disintegration/imaging v1.6.2
	github.com/flosch/pongo2/v6 v6.1.0
	github.com/go-jose/go-jose/v4 v4.1.9
	github.com/go-sql-driver/mysql v1.11.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/jlaffaye/ftp v0.2.4
	github.com/microcosm-cc/bluemonday v1.0.27
	github.com/pkg/sftp v1.13.13
	github.com/quic-go/quic-go v0.66.0
	github.com/tdewolff/parse/v2 v2.25.0
	github.com/ulikunitz/xz v0.5.18
	github.com/yuin/goldmark v1.8.7
	github.com/yuin/goldmark-highlighting/v2 v2.0.0-20230729083705-37449abec8cc
	golang.org/x/crypto v0.60.0
	golang.org/x/image v0.48.0
	golang.org/x/net v0.64.0
	golang.org/x/text v0.44.0
	google.golang.org/grpc v1.85.0
	google.golang.org/protobuf v1.36.12
	gopkg.in/yaml.v3 v3.0.1
	lukechampine.com/blake3 v1.5.3
	modernc.org/sqlite v1.64.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/aymerick/douceur v0.2.0 // indirect
	github.com/dlclark/regexp2/v2 v2.8.0 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/gorilla/css v1.0.1 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	github.com/klauspost/cpuid/v2 v2.4.0 // indirect
	github.com/kr/fs v0.1.0 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/quic-go/qpack v0.6.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260928230214-8a89bd6388cc // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)
