package model

import (
	"net/netip"

	"github.com/google/uuid"
)

// 对端的peer信息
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

// 本地信息
type LocalInfo struct {
	Name          string     `json:"name" gorm:"not null"`
	TunnelAddress netip.Addr `json:"tunnel_addr" gorm:"not null"` // dn11内的标准做法是使用/32的单ip作为隧道地址，且仅将隧道用于点对点通信
	ASN           uint32     `json:"asn" gorm:"not null"`
	PublicKey     string     `json:"public_key" gorm:"not null"`
	EndPoint      string     `json:"end_point" gorm:"not null"`
	IFName        string     `json:"if_name" gorm:"-:all"` // 接口名
	PrivateKey    string     `json:"private_key" gorm:"-:all"`
	ListenPort    uint16     `json:"listen_port" gorm:"-:all"`
	FireWallMark  string     `json:"firewall_mark" gorm:"-:all"` // 防火墙标记，非数据库字段
	KeepAlive     uint16     `json:"keep_alive" gorm:"-:all"`
	MTU           uint8      `json:"mtu" gorm:"-:all"`
}

// 渲染用信息
type RenderInfo struct {
	Peer  PeerInfo
	Local LocalInfo
}
