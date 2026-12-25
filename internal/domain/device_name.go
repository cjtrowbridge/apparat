// Defines the portable hostname label used in setup, pairing and cluster policy.
// Generic OS names and loopback addresses cannot identify a device to its peers.
package domain

import (
	"regexp"
	"strings"
	"unicode"
)

var hostnameLabel = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)

var genericAndroidName = regexp.MustCompile(`(?i)^android-[0-9a-f]{8,}$`)

func ValidDeviceName(name string) bool {
	switch strings.ToLower(name) {
	case "localhost", "localhost4", "localhost6", "ip6-localhost", "ip6-loopback", "loopback", "android", "unknown", "none":
		return false
	}
	return strings.Trim(name, "0123456789") != "" && hostnameLabel.MatchString(name) && !genericAndroidName.MatchString(name)
}

func SystemDeviceName(host string) string {
	host = strings.TrimSuffix(host, ".")
	parts := strings.Split(host, ".")
	for _, part := range parts {
		if !ValidDeviceName(part) {
			return ""
		}
	}
	return parts[0]
}

func (w ClusterDevice) DisplayName() string {
	for _, d := range w.Roster {
		if d.Worker && d.ID == w.Fingerprint {
			return d.DisplayName(w.Host)
		}
	}
	return (PoolDevice{ID: w.Fingerprint, Worker: true}).DisplayName(w.Host)
}

// DistinguishDeviceNames qualifies colliding labels in a newly built display map.
// Include unavailable owners so losing contact cannot change a surviving label.
func DistinguishDeviceNames(names map[string]string) map[string]string {
	deviceWords := func(s string) string {
		return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r)
		}), " ")
	}
	delete(names, "")
	count := map[string]int{}
	short := map[string]int{}
	for id, name := range names {
		key := deviceWords(name)
		count[key]++
		short[key+"/"+deviceWords(id[:min(8, len(id))])]++
	}
	for id, name := range names {
		key := deviceWords(name)
		if count[key] < 2 {
			continue
		}
		pin := id[:min(8, len(id))]
		if short[key+"/"+deviceWords(pin)] > 1 {
			pin = id
		}
		names[id] = name + " · " + pin
	}
	return names
}
