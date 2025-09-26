package model

import (
	"net/netip"

	"github.com/google/uuid"
)

// peer信息
type PeerInfo struct {
	UUID          uuid.UUID  `json:"uuid" gorm:"type:uuid;primaryKey"`
	Name          string     `json:"name" gorm:"not null"`
	Description   string     `json:"description"`
	TunnelAddress netip.Addr `json:"tunnel_addr" gorm:"not null"` // dn11内的标准做法是使用/32的单ip作为隧道地址，且仅将隧道用于点对点通信
	ASN           uint32     `json:"asn" gorm:"not null"`
	PublicKey     string     `json:"public_key" gorm:"not null"`
	EndPoint      string     `json:"end_point" gorm:"not null"`
	Approved      bool       `json:"approved" gorm:"not null;default:false"`
}

// 生成example
func ExamplePeerInfo() *PeerInfo {
	return &PeerInfo{
		UUID:          uuid.New(),
		Name:          "moncak",
		Description:   "我的endpoint在校内",
		TunnelAddress: netip.MustParseAddr("172.16.29.254"),
		ASN:           4211110712,
		PublicKey:     "examplepublickey1234567890abcdef",
		EndPoint:      "monblog.top:11111",
		Approved:      false,
	}
}

// 用于兼容monap的peer信息
// 后面准备直接在这个项目中实现monap的相关功能
type PeerInfoMonap struct {
	EndPoint  string     `json:"Endpoint"`
	PublicKey string     `json:"PublicKey"`
	ASN       uint32     `json:"ASN"`
	IP        netip.Addr `json:"IP"`
}
