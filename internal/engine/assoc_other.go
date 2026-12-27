//go:build !windows && !linux

package engine

import "errors"

// On macOS and Linux the system's own settings decide which app opens magnet links
// (see the user guide); Zipline doesn't change them.
// SetTorrentAssociation enables or disables .torrent and magnet OS file associations.
func SetTorrentAssociation(on bool) error { return setTorrentAssociation(on) }

// TorrentAssociation reports whether .torrent/magnet associations are supported and enabled.
func TorrentAssociation() (supported, on bool) { return torrentAssociation() }

func torrentAssociation() (supported, on bool) { return false, false }

func setTorrentAssociation(on bool) error {
	return errors.New("set this in your system's settings")
}
