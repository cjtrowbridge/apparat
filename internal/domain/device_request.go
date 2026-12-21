// Describe an incoming installation request without exposing its transfer payload.
// The daemon owns expiration and resolves every decision by the unique request ID.
package domain

type DeviceRequest struct {
	ID, Kind, Device, Host, OS, Address string
	Expires                             int64
}

func (r DeviceRequest) Purpose() string {
	if r.Kind == "identity" {
		return "Receive your encrypted identity and saved worker directory"
	}
	return "Join as a relay for your devices only"
}
