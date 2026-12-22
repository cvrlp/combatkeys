package visitor

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/netip"
	"strings"
)

const Header = "X-Visitor"

const homeNetworkBits = 64

type Identifier struct {
	addressHeader string
	key           []byte
}

func New(addressHeader string, key []byte) *Identifier {
	return &Identifier{addressHeader: addressHeader, key: key}
}

func (v *Identifier) Address(r *http.Request) string {
	signed := r.Header.Get(Header)
	if i := strings.LastIndexByte(signed, '.'); i >= 0 {
		address := signed[:i]
		if hmac.Equal([]byte(signed), []byte(v.sign(address))) {
			return address
		}
	}
	return v.caller(r)
}

func (v *Identifier) Sign(r *http.Request) string {
	return v.sign(v.caller(r))
}

func (v *Identifier) sign(address string) string {
	mac := hmac.New(sha256.New, v.key)
	mac.Write([]byte(address))
	return address + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (v *Identifier) caller(r *http.Request) string {
	address, err := netip.ParseAddr(r.Header.Get(v.addressHeader))
	if err != nil {
		return ""
	}
	address = address.Unmap().WithZone("")
	if address.Is4() {
		return address.String()
	}
	return netip.PrefixFrom(address, homeNetworkBits).Masked().String()
}
