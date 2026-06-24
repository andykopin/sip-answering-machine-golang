package media

import (
	"errors"
	"fmt"
	"log"

	"github.com/pion/sdp/v3"
)

// RTPPort is the local RTP port we advertise in SDP answers.
const RTPPort = 20000

// ErrNoSupportedCodec is returned when the offer contains no PCMU or PCMA.
var ErrNoSupportedCodec = errors.New("no supported codec in offer (require PCMU or PCMA)")

// SelectCodec picks PCMU (0) if offered, else PCMA (8).
// Returns (pt, rtpmap) or ErrNoSupportedCodec if neither is present.
func SelectCodec(offer *sdp.SessionDescription) (pt string, rtpmap string, err error) {
	for _, m := range offer.MediaDescriptions {
		if m.MediaName.Media != "audio" {
			continue
		}
		hasPCMU, hasPCMA := false, false
		for _, f := range m.MediaName.Formats {
			switch f {
			case "0":
				hasPCMU = true
			case "8":
				hasPCMA = true
			}
		}
		if hasPCMU {
			return "0", "0 PCMU/8000", nil
		}
		if hasPCMA {
			return "8", "8 PCMA/8000", nil
		}
	}
	return "", "", ErrNoSupportedCodec
}

// ParseOffer parses a raw SDP body into a SessionDescription.
func ParseOffer(body []byte) (*sdp.SessionDescription, error) {
	var offer sdp.SessionDescription
	if err := offer.Unmarshal(body); err != nil {
		return nil, err
	}
	return &offer, nil
}

// LogOffer logs the parsed SDP offer details.
func LogOffer(offer *sdp.SessionDescription) {
	if offer.ConnectionInformation != nil {
		log.Printf("SDP connection: %s %s %s",
			offer.ConnectionInformation.NetworkType,
			offer.ConnectionInformation.AddressType,
			offer.ConnectionInformation.Address.Address,
		)
	}

	log.Printf("SDP version=%d, origin=%s, session=%q", offer.Version, offer.Origin.Username, offer.SessionName)
	for _, m := range offer.MediaDescriptions {
		log.Printf("  media: %s %d/%s %s", m.MediaName.Media, m.MediaName.Port.Value, m.MediaName.Protos, m.MediaName.Formats)
		for _, a := range m.Attributes {
			log.Printf("    a=%s:%s", a.Key, a.Value)
		}
	}
}

// ExtractRTPAddr extracts the RTP connection address (host:port) for the audio
// media from the SDP offer. Media-level connection info takes precedence over
// session-level. Returns an error if no audio media is found or no address is present.
func ExtractRTPAddr(offer *sdp.SessionDescription) (string, error) {
	for _, m := range offer.MediaDescriptions {
		if m.MediaName.Media != "audio" {
			continue
		}
		host := ""
		if m.ConnectionInformation != nil {
			host = m.ConnectionInformation.Address.Address
		} else if offer.ConnectionInformation != nil {
			host = offer.ConnectionInformation.Address.Address
		}
		if host == "" {
			return "", errors.New("no connection address in SDP offer")
		}
		return fmt.Sprintf("%s:%d", host, m.MediaName.Port.Value), nil
	}
	return "", errors.New("no audio media in SDP offer")
}

// BuildAnswer generates an SDP answer using the given codec (pt, rtpmap).
func BuildAnswer(offer *sdp.SessionDescription, pt, rtpmap string) ([]byte, error) {
	localIP := "127.0.0.1"
	if offer.ConnectionInformation != nil {
		localIP = offer.ConnectionInformation.Address.Address
	}

	answer := sdp.SessionDescription{
		Version: 0,
		Origin: sdp.Origin{
			Username:       "-",
			SessionID:      0,
			SessionVersion: 0,
			NetworkType:    "IN",
			AddressType:    "IP4",
			UnicastAddress: localIP,
		},
		SessionName: "answering-machine",
		ConnectionInformation: &sdp.ConnectionInformation{
			NetworkType: "IN",
			AddressType: "IP4",
			Address:     &sdp.Address{Address: localIP},
		},
		TimeDescriptions: []sdp.TimeDescription{
			{Timing: sdp.Timing{StartTime: 0, StopTime: 0}},
		},
		MediaDescriptions: []*sdp.MediaDescription{
			{
				MediaName: sdp.MediaName{
					Media:   "audio",
					Port:    sdp.RangedPort{Value: RTPPort},
					Protos:  []string{"RTP", "AVP"},
					Formats: []string{pt},
				},
				Attributes: []sdp.Attribute{
					{Key: "rtpmap", Value: rtpmap},
					{Key: "sendrecv"},
				},
			},
		},
	}

	return answer.Marshal()
}
