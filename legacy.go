package youdu

import "context"

// 本文件为旧式结构体（可以直接填写字段使用的 Org/Appmsg/...）提供基础设施适配：
//   - client(): 若结构体绑定过 Client 则复用其独立状态，否则按字段构造共享全局状态的旧式客户端；
//   - context(): WithContext 注入的 context（默认 Background）；
//   - WithContext(): 返回结构体浅拷贝并携带 context，供需要取消/超时控制的调用链使用。

func (o *Org) client() *Client {
	if o.bound != nil {
		return o.bound
	}
	return clientFromLegacy(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
}
func (o *Org) context() context.Context {
	if o.ctx != nil {
		return o.ctx
	}
	return context.Background()
}
func (o *Org) WithContext(ctx context.Context) *Org {
	n := *o
	if ctx == nil {
		ctx = context.Background()
	}
	n.ctx = ctx
	return &n
}

func (o *Appmsg) client() *Client {
	if o.bound != nil {
		return o.bound
	}
	return clientFromLegacy(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
}
func (o *Appmsg) context() context.Context {
	if o.ctx != nil {
		return o.ctx
	}
	return context.Background()
}
func (o *Appmsg) WithContext(ctx context.Context) *Appmsg {
	n := *o
	if ctx == nil {
		ctx = context.Background()
	}
	n.ctx = ctx
	return &n
}

func (o *SessionMsg) client() *Client {
	if o.bound != nil {
		return o.bound
	}
	return clientFromLegacy(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
}
func (o *SessionMsg) context() context.Context {
	if o.ctx != nil {
		return o.ctx
	}
	return context.Background()
}
func (o *SessionMsg) WithContext(ctx context.Context) *SessionMsg {
	n := *o
	if ctx == nil {
		ctx = context.Background()
	}
	n.ctx = ctx
	return &n
}

func (o *Media) client() *Client {
	if o.bound != nil {
		return o.bound
	}
	return clientFromLegacy(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
}
func (o *Media) context() context.Context {
	if o.ctx != nil {
		return o.ctx
	}
	return context.Background()
}
func (o *Media) WithContext(ctx context.Context) *Media {
	n := *o
	if ctx == nil {
		ctx = context.Background()
	}
	n.ctx = ctx
	return &n
}

func (o *Avatar) client() *Client {
	if o.bound != nil {
		return o.bound
	}
	return clientFromLegacy(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
}
func (o *Avatar) context() context.Context {
	if o.ctx != nil {
		return o.ctx
	}
	return context.Background()
}
func (o *Avatar) WithContext(ctx context.Context) *Avatar {
	n := *o
	if ctx == nil {
		ctx = context.Background()
	}
	n.ctx = ctx
	return &n
}

func (o *PopWindowMsg) client() *Client {
	if o.bound != nil {
		return o.bound
	}
	return clientFromLegacy(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
}
func (o *PopWindowMsg) context() context.Context {
	if o.ctx != nil {
		return o.ctx
	}
	return context.Background()
}
func (o *PopWindowMsg) WithContext(ctx context.Context) *PopWindowMsg {
	n := *o
	if ctx == nil {
		ctx = context.Background()
	}
	n.ctx = ctx
	return &n
}

func (o *Badge) client() *Client {
	if o.bound != nil {
		return o.bound
	}
	return clientFromLegacy(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
}
func (o *Badge) context() context.Context {
	if o.ctx != nil {
		return o.ctx
	}
	return context.Background()
}
func (o *Badge) WithContext(ctx context.Context) *Badge {
	n := *o
	if ctx == nil {
		ctx = context.Background()
	}
	n.ctx = ctx
	return &n
}

func (o *MsgExport) client() *Client {
	if o.bound != nil {
		return o.bound
	}
	return clientFromLegacy(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
}
func (o *MsgExport) context() context.Context {
	if o.ctx != nil {
		return o.ctx
	}
	return context.Background()
}
func (o *MsgExport) WithContext(ctx context.Context) *MsgExport {
	n := *o
	if ctx == nil {
		ctx = context.Background()
	}
	n.ctx = ctx
	return &n
}

func (o *ThirdAuth) client() *Client {
	if o.bound != nil {
		return o.bound
	}
	return clientFromLegacy(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
}
func (o *ThirdAuth) context() context.Context {
	if o.ctx != nil {
		return o.ctx
	}
	return context.Background()
}
func (o *ThirdAuth) WithContext(ctx context.Context) *ThirdAuth {
	n := *o
	if ctx == nil {
		ctx = context.Background()
	}
	n.ctx = ctx
	return &n
}

func (o *OrgReplace) client() *Client {
	if o.bound != nil {
		return o.bound
	}
	return clientFromLegacy(o.Server, o.Buin, o.AppId, o.EncodedAesKey)
}
func (o *OrgReplace) context() context.Context {
	if o.ctx != nil {
		return o.ctx
	}
	return context.Background()
}
func (o *OrgReplace) WithContext(ctx context.Context) *OrgReplace {
	n := *o
	if ctx == nil {
		ctx = context.Background()
	}
	n.ctx = ctx
	return &n
}

func (o *Sso) client() *Client {
	if o.bound != nil {
		return o.bound
	}
	return clientFromLegacy(o.Server, o.Buin, "", "")
}
func (o *Sso) context() context.Context {
	if o.ctx != nil {
		return o.ctx
	}
	return context.Background()
}
func (o *Sso) WithContext(ctx context.Context) *Sso {
	n := *o
	if ctx == nil {
		ctx = context.Background()
	}
	n.ctx = ctx
	return &n
}
