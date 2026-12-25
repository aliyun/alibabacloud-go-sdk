// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPaiDashboard interface {
	dara.Model
	String() string
	GoString() string
	SetCreationTime(v string) *PaiDashboard
	GetCreationTime() *string
	SetCreatorId(v string) *PaiDashboard
	GetCreatorId() *string
	SetDashboardId(v string) *PaiDashboard
	GetDashboardId() *string
	SetDisplayName(v string) *PaiDashboard
	GetDisplayName() *string
	SetEnablePublicIngest(v bool) *PaiDashboard
	GetEnablePublicIngest() *bool
	SetFailureReason(v string) *PaiDashboard
	GetFailureReason() *string
	SetImportAllowlist(v []*string) *PaiDashboard
	GetImportAllowlist() []*string
	SetImportFailureReason(v string) *PaiDashboard
	GetImportFailureReason() *string
	SetImportMountSummary(v *PaiDashboardImportMountSummary) *PaiDashboard
	GetImportMountSummary() *PaiDashboardImportMountSummary
	SetImportMounts(v []*PaiDashboardImportMount) *PaiDashboard
	GetImportMounts() []*PaiDashboardImportMount
	SetImportStatus(v string) *PaiDashboard
	GetImportStatus() *string
	SetModifiedTime(v string) *PaiDashboard
	GetModifiedTime() *string
	SetNasDataSourceId(v string) *PaiDashboard
	GetNasDataSourceId() *string
	SetNasPath(v string) *PaiDashboard
	GetNasPath() *string
	SetNasUri(v string) *PaiDashboard
	GetNasUri() *string
	SetPodResources(v *PaiDashboardPodResources) *PaiDashboard
	GetPodResources() *PaiDashboardPodResources
	SetPriority(v int32) *PaiDashboard
	GetPriority() *int32
	SetPrivateIp(v string) *PaiDashboard
	GetPrivateIp() *string
	SetPublicEipId(v string) *PaiDashboard
	GetPublicEipId() *string
	SetPublicGatewayId(v string) *PaiDashboard
	GetPublicGatewayId() *string
	SetPublicGatewayType(v string) *PaiDashboard
	GetPublicGatewayType() *string
	SetPublicIngestEndpoint(v string) *PaiDashboard
	GetPublicIngestEndpoint() *string
	SetPublicIngestPort(v int32) *PaiDashboard
	GetPublicIngestPort() *int32
	SetPublicIngestReason(v string) *PaiDashboard
	GetPublicIngestReason() *string
	SetPublicIngestStatus(v string) *PaiDashboard
	GetPublicIngestStatus() *string
	SetPublicIngestUrl(v string) *PaiDashboard
	GetPublicIngestUrl() *string
	SetPublicPort(v int32) *PaiDashboard
	GetPublicPort() *int32
	SetQuotaId(v string) *PaiDashboard
	GetQuotaId() *string
	SetRevision(v int64) *PaiDashboard
	GetRevision() *int64
	SetSdkPort(v int32) *PaiDashboard
	GetSdkPort() *int32
	SetSdkServiceName(v string) *PaiDashboard
	GetSdkServiceName() *string
	SetSecurityGroupId(v string) *PaiDashboard
	GetSecurityGroupId() *string
	SetStatus(v string) *PaiDashboard
	GetStatus() *string
	SetVSwitchId(v string) *PaiDashboard
	GetVSwitchId() *string
	SetVpcDomainIngestUrl(v string) *PaiDashboard
	GetVpcDomainIngestUrl() *string
	SetVpcId(v string) *PaiDashboard
	GetVpcId() *string
	SetVpcIngestUrl(v string) *PaiDashboard
	GetVpcIngestUrl() *string
	SetWebPort(v int32) *PaiDashboard
	GetWebPort() *int32
	SetWebUrl(v string) *PaiDashboard
	GetWebUrl() *string
	SetWorkspaceId(v string) *PaiDashboard
	GetWorkspaceId() *string
}

type PaiDashboard struct {
	// 实例创建时间，采用 RFC 3339 格式
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// 实例创建人的用户 ID
	//
	// example:
	//
	// 123456789
	CreatorId *string `json:"CreatorId,omitempty" xml:"CreatorId,omitempty"`
	// 托管 Dashboard 实例 ID
	//
	// example:
	//
	// pdb0123456789abc
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// 用户指定的实例名称
	//
	// example:
	//
	// training-dashboard
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// 是否申请开启公网写入；不等同于公网入口已就绪
	//
	// example:
	//
	// false
	EnablePublicIngest *bool `json:"EnablePublicIngest,omitempty" xml:"EnablePublicIngest,omitempty"`
	// 实例操作或资源准备失败的原因，有失败时返回
	//
	// example:
	//
	// Insufficient quota
	FailureReason *string `json:"FailureReason,omitempty" xml:"FailureReason,omitempty"`
	// 仅 GetPaiDashboard 返回白名单明细。空数组关闭路径导入。
	//
	// example:
	//
	// ["/mnt/imports/a1b2c3d4e5f6/experiments/2026"]
	ImportAllowlist []*string `json:"ImportAllowlist,omitempty" xml:"ImportAllowlist,omitempty" type:"Repeated"`
	// example:
	//
	// The imported dataset version is not published yet.
	ImportFailureReason *string `json:"ImportFailureReason,omitempty" xml:"ImportFailureReason,omitempty"`
	// 包含数量、存储类型和发布状态。
	ImportMountSummary *PaiDashboardImportMountSummary `json:"ImportMountSummary,omitempty" xml:"ImportMountSummary,omitempty"`
	// 仅 GetPaiDashboard 返回挂载明细。
	ImportMounts []*PaiDashboardImportMount `json:"ImportMounts,omitempty" xml:"ImportMounts,omitempty" type:"Repeated"`
	// Published 表示配置已向工作负载发布。
	//
	// example:
	//
	// Published
	ImportStatus *string `json:"ImportStatus,omitempty" xml:"ImportStatus,omitempty"`
	// 列表中的实例记录更新时间，采用 RFC 3339 格式
	//
	// example:
	//
	// 2026-12-21T00:00:00Z
	ModifiedTime *string `json:"ModifiedTime,omitempty" xml:"ModifiedTime,omitempty"`
	// 工作空间内用于持久化的 NAS 数据源 ID
	//
	// example:
	//
	// d-nasexample
	NasDataSourceId *string `json:"NasDataSourceId,omitempty" xml:"NasDataSourceId,omitempty"`
	// NAS 内专供该实例使用的绝对子目录
	//
	// example:
	//
	// /dashboards/training-dashboard
	NasPath *string `json:"NasPath,omitempty" xml:"NasPath,omitempty"`
	// 主目录使用 URI 直挂时，由 GetPaiDashboard 返回。
	//
	// example:
	//
	// nas://0b7974854d.cn-hangzhou/training/
	NasUri *string `json:"NasUri,omitempty" xml:"NasUri,omitempty"`
	// 单个 Pod 的资源配置
	//
	// example:
	//
	// {"Cpu":2,"MemoryGiB":4,"Gpu":0}
	PodResources *PaiDashboardPodResources `json:"PodResources,omitempty" xml:"PodResources,omitempty"`
	// Dashboard 的 Quota 队列优先级，取值 1–9。未设置的实例使用 9。
	//
	// example:
	//
	// 9
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// 当前实例用户 VPC 网卡 IP，可随 Pod 重建变化
	//
	// example:
	//
	// 192.0.2.10
	PrivateIp *string `json:"PrivateIp,omitempty" xml:"PrivateIp,omitempty"`
	// NAT 模式下的弹性公网 IP ID
	//
	// example:
	//
	// eip-bp1example
	PublicEipId *string `json:"PublicEipId,omitempty" xml:"PublicEipId,omitempty"`
	// 配置的 NAT 网关或公网 NLB ID
	//
	// example:
	//
	// ngw-bp1example
	PublicGatewayId *string `json:"PublicGatewayId,omitempty" xml:"PublicGatewayId,omitempty"`
	// 公网接入方式 NAT 或 NLB，未配置时默认为 NLB
	//
	// example:
	//
	// NAT
	PublicGatewayType *string `json:"PublicGatewayType,omitempty" xml:"PublicGatewayType,omitempty"`
	// 已验证的公网转发地址：NAT 公网 IP 或 NLB 域名，供排查使用
	//
	// example:
	//
	// sdk.example.com
	PublicIngestEndpoint *string `json:"PublicIngestEndpoint,omitempty" xml:"PublicIngestEndpoint,omitempty"`
	// 已生效的实际公网访问端口，包含自动分配结果
	//
	// example:
	//
	// 32097
	PublicIngestPort *int32 `json:"PublicIngestPort,omitempty" xml:"PublicIngestPort,omitempty"`
	// 公网写入状态的补充说明，可用于定位未就绪原因
	//
	// example:
	//
	// Listener is being prepared
	PublicIngestReason *string `json:"PublicIngestReason,omitempty" xml:"PublicIngestReason,omitempty"`
	// 公网写入状态：Disabled、Pending、Invalid 或 Ready
	//
	// example:
	//
	// Ready
	PublicIngestStatus *string `json:"PublicIngestStatus,omitempty" xml:"PublicIngestStatus,omitempty"`
	// 仅当公网监听、证书、来源限制和路由均就绪时返回完整 HTTPS 地址
	//
	// example:
	//
	// https://sdk.example.com:32097/
	PublicIngestUrl *string `json:"PublicIngestUrl,omitempty" xml:"PublicIngestUrl,omitempty"`
	// 配置中要求的公网端口，0 表示自动分配
	//
	// example:
	//
	// 32097
	PublicPort *int32 `json:"PublicPort,omitempty" xml:"PublicPort,omitempty"`
	// 实例使用的 quota ID
	//
	// example:
	//
	// quota-example01
	QuotaId *string `json:"QuotaId,omitempty" xml:"QuotaId,omitempty"`
	// 实例配置版本，写入前从详情获取最新值
	//
	// example:
	//
	// 3
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// Dashboard SDK 容器监听端口，默认 8197
	//
	// example:
	//
	// 8197
	SdkPort *int32 `json:"SdkPort,omitempty" xml:"SdkPort,omitempty"`
	// SDK 服务名称，默认 Dashboard SDK
	//
	// example:
	//
	// Dashboard SDK
	SdkServiceName *string `json:"SdkServiceName,omitempty" xml:"SdkServiceName,omitempty"`
	// 实例使用的安全组 ID
	//
	// example:
	//
	// sg-bp1example
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// 实例当前的生命周期状态
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 实例使用的交换机 ID
	//
	// example:
	//
	// vsw-bp1example
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// 实例运行且私网 DNS 就绪时返回，供用户 VPC 内的 SDK 写入数据。
	//
	// example:
	//
	// http://pdb0123456789abc-sdk.pai.internal:8197
	VpcDomainIngestUrl *string `json:"VpcDomainIngestUrl,omitempty" xml:"VpcDomainIngestUrl,omitempty"`
	// 实例所属专有网络 ID
	//
	// example:
	//
	// vpc-bp1example
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// VPC SDK 写入的完整 HTTPS 地址
	//
	// example:
	//
	// https://sdk-internal.example.com/
	VpcIngestUrl *string `json:"VpcIngestUrl,omitempty" xml:"VpcIngestUrl,omitempty"`
	// PAI 网页代理的后端端口，不对训练客户端暴露
	//
	// example:
	//
	// 8196
	WebPort *int32 `json:"WebPort,omitempty" xml:"WebPort,omitempty"`
	// 需要 PAI 登录和工作空间授权的网页地址
	//
	// example:
	//
	// https://dashboard.example.com/
	WebUrl *string `json:"WebUrl,omitempty" xml:"WebUrl,omitempty"`
	// 实例所属工作空间 ID
	//
	// example:
	//
	// 123456
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s PaiDashboard) String() string {
	return dara.Prettify(s)
}

func (s PaiDashboard) GoString() string {
	return s.String()
}

func (s *PaiDashboard) GetCreationTime() *string {
	return s.CreationTime
}

func (s *PaiDashboard) GetCreatorId() *string {
	return s.CreatorId
}

func (s *PaiDashboard) GetDashboardId() *string {
	return s.DashboardId
}

func (s *PaiDashboard) GetDisplayName() *string {
	return s.DisplayName
}

func (s *PaiDashboard) GetEnablePublicIngest() *bool {
	return s.EnablePublicIngest
}

func (s *PaiDashboard) GetFailureReason() *string {
	return s.FailureReason
}

func (s *PaiDashboard) GetImportAllowlist() []*string {
	return s.ImportAllowlist
}

func (s *PaiDashboard) GetImportFailureReason() *string {
	return s.ImportFailureReason
}

func (s *PaiDashboard) GetImportMountSummary() *PaiDashboardImportMountSummary {
	return s.ImportMountSummary
}

func (s *PaiDashboard) GetImportMounts() []*PaiDashboardImportMount {
	return s.ImportMounts
}

func (s *PaiDashboard) GetImportStatus() *string {
	return s.ImportStatus
}

func (s *PaiDashboard) GetModifiedTime() *string {
	return s.ModifiedTime
}

func (s *PaiDashboard) GetNasDataSourceId() *string {
	return s.NasDataSourceId
}

func (s *PaiDashboard) GetNasPath() *string {
	return s.NasPath
}

func (s *PaiDashboard) GetNasUri() *string {
	return s.NasUri
}

func (s *PaiDashboard) GetPodResources() *PaiDashboardPodResources {
	return s.PodResources
}

func (s *PaiDashboard) GetPriority() *int32 {
	return s.Priority
}

func (s *PaiDashboard) GetPrivateIp() *string {
	return s.PrivateIp
}

func (s *PaiDashboard) GetPublicEipId() *string {
	return s.PublicEipId
}

func (s *PaiDashboard) GetPublicGatewayId() *string {
	return s.PublicGatewayId
}

func (s *PaiDashboard) GetPublicGatewayType() *string {
	return s.PublicGatewayType
}

func (s *PaiDashboard) GetPublicIngestEndpoint() *string {
	return s.PublicIngestEndpoint
}

func (s *PaiDashboard) GetPublicIngestPort() *int32 {
	return s.PublicIngestPort
}

func (s *PaiDashboard) GetPublicIngestReason() *string {
	return s.PublicIngestReason
}

func (s *PaiDashboard) GetPublicIngestStatus() *string {
	return s.PublicIngestStatus
}

func (s *PaiDashboard) GetPublicIngestUrl() *string {
	return s.PublicIngestUrl
}

func (s *PaiDashboard) GetPublicPort() *int32 {
	return s.PublicPort
}

func (s *PaiDashboard) GetQuotaId() *string {
	return s.QuotaId
}

func (s *PaiDashboard) GetRevision() *int64 {
	return s.Revision
}

func (s *PaiDashboard) GetSdkPort() *int32 {
	return s.SdkPort
}

func (s *PaiDashboard) GetSdkServiceName() *string {
	return s.SdkServiceName
}

func (s *PaiDashboard) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *PaiDashboard) GetStatus() *string {
	return s.Status
}

func (s *PaiDashboard) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *PaiDashboard) GetVpcDomainIngestUrl() *string {
	return s.VpcDomainIngestUrl
}

func (s *PaiDashboard) GetVpcId() *string {
	return s.VpcId
}

func (s *PaiDashboard) GetVpcIngestUrl() *string {
	return s.VpcIngestUrl
}

func (s *PaiDashboard) GetWebPort() *int32 {
	return s.WebPort
}

func (s *PaiDashboard) GetWebUrl() *string {
	return s.WebUrl
}

func (s *PaiDashboard) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *PaiDashboard) SetCreationTime(v string) *PaiDashboard {
	s.CreationTime = &v
	return s
}

func (s *PaiDashboard) SetCreatorId(v string) *PaiDashboard {
	s.CreatorId = &v
	return s
}

func (s *PaiDashboard) SetDashboardId(v string) *PaiDashboard {
	s.DashboardId = &v
	return s
}

func (s *PaiDashboard) SetDisplayName(v string) *PaiDashboard {
	s.DisplayName = &v
	return s
}

func (s *PaiDashboard) SetEnablePublicIngest(v bool) *PaiDashboard {
	s.EnablePublicIngest = &v
	return s
}

func (s *PaiDashboard) SetFailureReason(v string) *PaiDashboard {
	s.FailureReason = &v
	return s
}

func (s *PaiDashboard) SetImportAllowlist(v []*string) *PaiDashboard {
	s.ImportAllowlist = v
	return s
}

func (s *PaiDashboard) SetImportFailureReason(v string) *PaiDashboard {
	s.ImportFailureReason = &v
	return s
}

func (s *PaiDashboard) SetImportMountSummary(v *PaiDashboardImportMountSummary) *PaiDashboard {
	s.ImportMountSummary = v
	return s
}

func (s *PaiDashboard) SetImportMounts(v []*PaiDashboardImportMount) *PaiDashboard {
	s.ImportMounts = v
	return s
}

func (s *PaiDashboard) SetImportStatus(v string) *PaiDashboard {
	s.ImportStatus = &v
	return s
}

func (s *PaiDashboard) SetModifiedTime(v string) *PaiDashboard {
	s.ModifiedTime = &v
	return s
}

func (s *PaiDashboard) SetNasDataSourceId(v string) *PaiDashboard {
	s.NasDataSourceId = &v
	return s
}

func (s *PaiDashboard) SetNasPath(v string) *PaiDashboard {
	s.NasPath = &v
	return s
}

func (s *PaiDashboard) SetNasUri(v string) *PaiDashboard {
	s.NasUri = &v
	return s
}

func (s *PaiDashboard) SetPodResources(v *PaiDashboardPodResources) *PaiDashboard {
	s.PodResources = v
	return s
}

func (s *PaiDashboard) SetPriority(v int32) *PaiDashboard {
	s.Priority = &v
	return s
}

func (s *PaiDashboard) SetPrivateIp(v string) *PaiDashboard {
	s.PrivateIp = &v
	return s
}

func (s *PaiDashboard) SetPublicEipId(v string) *PaiDashboard {
	s.PublicEipId = &v
	return s
}

func (s *PaiDashboard) SetPublicGatewayId(v string) *PaiDashboard {
	s.PublicGatewayId = &v
	return s
}

func (s *PaiDashboard) SetPublicGatewayType(v string) *PaiDashboard {
	s.PublicGatewayType = &v
	return s
}

func (s *PaiDashboard) SetPublicIngestEndpoint(v string) *PaiDashboard {
	s.PublicIngestEndpoint = &v
	return s
}

func (s *PaiDashboard) SetPublicIngestPort(v int32) *PaiDashboard {
	s.PublicIngestPort = &v
	return s
}

func (s *PaiDashboard) SetPublicIngestReason(v string) *PaiDashboard {
	s.PublicIngestReason = &v
	return s
}

func (s *PaiDashboard) SetPublicIngestStatus(v string) *PaiDashboard {
	s.PublicIngestStatus = &v
	return s
}

func (s *PaiDashboard) SetPublicIngestUrl(v string) *PaiDashboard {
	s.PublicIngestUrl = &v
	return s
}

func (s *PaiDashboard) SetPublicPort(v int32) *PaiDashboard {
	s.PublicPort = &v
	return s
}

func (s *PaiDashboard) SetQuotaId(v string) *PaiDashboard {
	s.QuotaId = &v
	return s
}

func (s *PaiDashboard) SetRevision(v int64) *PaiDashboard {
	s.Revision = &v
	return s
}

func (s *PaiDashboard) SetSdkPort(v int32) *PaiDashboard {
	s.SdkPort = &v
	return s
}

func (s *PaiDashboard) SetSdkServiceName(v string) *PaiDashboard {
	s.SdkServiceName = &v
	return s
}

func (s *PaiDashboard) SetSecurityGroupId(v string) *PaiDashboard {
	s.SecurityGroupId = &v
	return s
}

func (s *PaiDashboard) SetStatus(v string) *PaiDashboard {
	s.Status = &v
	return s
}

func (s *PaiDashboard) SetVSwitchId(v string) *PaiDashboard {
	s.VSwitchId = &v
	return s
}

func (s *PaiDashboard) SetVpcDomainIngestUrl(v string) *PaiDashboard {
	s.VpcDomainIngestUrl = &v
	return s
}

func (s *PaiDashboard) SetVpcId(v string) *PaiDashboard {
	s.VpcId = &v
	return s
}

func (s *PaiDashboard) SetVpcIngestUrl(v string) *PaiDashboard {
	s.VpcIngestUrl = &v
	return s
}

func (s *PaiDashboard) SetWebPort(v int32) *PaiDashboard {
	s.WebPort = &v
	return s
}

func (s *PaiDashboard) SetWebUrl(v string) *PaiDashboard {
	s.WebUrl = &v
	return s
}

func (s *PaiDashboard) SetWorkspaceId(v string) *PaiDashboard {
	s.WorkspaceId = &v
	return s
}

func (s *PaiDashboard) Validate() error {
	if s.ImportMountSummary != nil {
		if err := s.ImportMountSummary.Validate(); err != nil {
			return err
		}
	}
	if s.ImportMounts != nil {
		for _, item := range s.ImportMounts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PodResources != nil {
		if err := s.PodResources.Validate(); err != nil {
			return err
		}
	}
	return nil
}
