#!/bin/bash
# Installs aegon-cli from the public Aegon robots apt repo, exactly as the docs describe.
# Run in a clean Debian/Ubuntu container as root. Set EXPECTED_VERSION (no
# leading v) to assert the installed version, retrying while the repo index
# catches up after an upload.
set -euo pipefail

# Artifact Registry republishes the signed index (InRelease/Packages)
# asynchronously after an upload, so a freshly released version can be briefly
# absent from the repo even though the upload itself succeeded. Wait it out.
ATTEMPTS=20
SLEEP_SECONDS=30

apt-get update -qq
apt-get install -yqq curl gpg ca-certificates >/dev/null

curl -fsSL https://us-apt.pkg.dev/doc/repo-signing-key.gpg | gpg --dearmor -o /usr/share/keyrings/aegon.gpg
echo "deb [signed-by=/usr/share/keyrings/aegon.gpg] https://us-apt.pkg.dev/projects/static-file-server-310021 aegon main" \
	> /etc/apt/sources.list.d/aegon.list

apt-get update -qq

if [ -n "${EXPECTED_VERSION:-}" ]; then
	for attempt in $(seq 1 "$ATTEMPTS"); do
		# Capture before matching. Piping into `grep -q` makes grep exit on the
		# first match, killing apt-cache with SIGPIPE (141); `set -o pipefail`
		# then reports the pipeline as failed even though the match succeeded.
		policy=$(apt-cache policy aegon-cli)

		# Match on Candidate rather than mere presence in the version table:
		# Candidate is the version `apt-get install aegon-cli` will actually pick,
		# and it keeps 1.2.0 from matching an unrelated 21.2.01.
		case $policy in
		*"Candidate: $EXPECTED_VERSION"*) break ;;
		esac

		if [ "$attempt" = "$ATTEMPTS" ]; then
			echo "version $EXPECTED_VERSION never appeared in the repo; apt-cache policy reported:" >&2
			echo "$policy" >&2
			exit 1
		fi

		sleep "$SLEEP_SECONDS"
		apt-get update -qq
	done
fi

apt-get install -yqq aegon-cli >/dev/null
aegon version
if [ -n "${EXPECTED_VERSION:-}" ]; then
	installed=$(aegon version)
	case $installed in
	*"$EXPECTED_VERSION"*) ;;
	*)
		echo "installed aegon reports '$installed', expected $EXPECTED_VERSION" >&2
		exit 1
		;;
	esac
fi

# `aegon update` must go through apt and leave dpkg-owned files untouched
# (dpkg -V exits 0 even when it reports differences, so assert on its output)
aegon update
if [ -n "$(dpkg -V aegon-cli)" ]; then
	echo "aegon update modified dpkg-owned files:" >&2
	dpkg -V aegon-cli >&2
	exit 1
fi

echo "apt e2e OK: $(aegon version)"
