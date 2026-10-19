package confgen

import (
	"bytes"
	"text/template"
	"web_autopeer/internal/model"
)

// 生成渲染用信息
func GenerateRenderInfo(peer model.PeerInfo, local model.LocalInfo) model.RenderInfo {
	return model.RenderInfo{
		Peer:  peer,
		Local: local,
	}
}

// 渲染wg配置
func RenderWGConfig(renderInfo model.RenderInfo) (string, error) {
	tmpl, err := template.New("wg").ParseFiles("builtin/wireguard.conf.tmpl")
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, renderInfo); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// 渲染bird配置
func RenderBirdConfig(renderInfo model.RenderInfo, path string) (string, error) {
	tmpl, err := template.New("bird").ParseFiles(path)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, renderInfo); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// 渲染wg for share配置
func RenderWGShareConfig(renderInfo model.RenderInfo) (string, error) {
	tmpl, err := template.New("wgshare").ParseFiles("builtin/share.wireguard.conf.tmpl")
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, renderInfo); err != nil {
		return "", err
	}

	return buf.String(), nil
}
