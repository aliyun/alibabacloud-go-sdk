// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPaiDashboard interface {
	dara.Model
	String() string
	GoString() string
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
	// The ID of the managed Dashboard instance.
	//
	// example:
	//
	// pdb0123456789abc
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The user-specified name of the instance.
	//
	// example:
	//
	// training-dashboard
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// Specifies whether to request enabling public network write access. This does not mean that the public network endpoint is ready.
	//
	// example:
	//
	// false
	EnablePublicIngest *bool `json:"EnablePublicIngest,omitempty" xml:"EnablePublicIngest,omitempty"`
	// The reason for the instance operation or resource preparation failure. This is returned only when a failure occurs.
	//
	// example:
	//
	// Insufficient quota
	FailureReason *string `json:"FailureReason,omitempty" xml:"FailureReason,omitempty"`
	// The server-side import path whitelist. Whitelist details are returned only by GetPaiDashboard. An empty array disables path import.
	//
	// example:
	//
	// ["/mnt/imports/a1b2c3d4e5f6/experiments/2026"]
	ImportAllowlist []*string `json:"ImportAllowlist,omitempty" xml:"ImportAllowlist,omitempty" type:"Repeated"`
	// The reason why the import configuration is incomplete or rolled back.
	//
	// example:
	//
	// The imported dataset version is not published yet.
	ImportFailureReason *string `json:"ImportFailureReason,omitempty" xml:"ImportFailureReason,omitempty"`
	// The import mount summary, including the count, storage type, and publish status.
	ImportMountSummary *PaiDashboardImportMountSummary `json:"ImportMountSummary,omitempty" xml:"ImportMountSummary,omitempty"`
	// The read-only mounts and container paths. Mount details are returned only by GetPaiDashboard.
	ImportMounts []*PaiDashboardImportMount `json:"ImportMounts,omitempty" xml:"ImportMounts,omitempty" type:"Repeated"`
	// The import configuration status. A value of Published indicates that the configuration has been published to the workload.
	//
	// example:
	//
	// Published
	ImportStatus *string `json:"ImportStatus,omitempty" xml:"ImportStatus,omitempty"`
	// The ID of the NAS data source used for persistence in the workspace.
	//
	// example:
	//
	// d-nasexample
	NasDataSourceId *string `json:"NasDataSourceId,omitempty" xml:"NasDataSourceId,omitempty"`
	// The absolute subdirectory in NAS dedicated to the instance.
	//
	// example:
	//
	// /dashboards/training-dashboard
	NasPath *string `json:"NasPath,omitempty" xml:"NasPath,omitempty"`
	// The direct mount URI for the home directory. This is returned by GetPaiDashboard when URI direct mounting is used.
	//
	// example:
	//
	// nas://0b7974854d.cn-hangzhou/training/
	NasUri *string `json:"NasUri,omitempty" xml:"NasUri,omitempty"`
	// The resource configuration for a single pod.
	//
	// example:
	//
	// {"Cpu":2,"MemoryGiB":4,"Gpu":0}
	PodResources *PaiDashboardPodResources `json:"PodResources,omitempty" xml:"PodResources,omitempty"`
	// The quota queue priority of the Dashboard. Valid values: 1 to 9. Default value: 9.
	//
	// example:
	//
	// 9
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The private IP address of the current instance in the user VPC. This may change when the pod is rebuilt.
	//
	// example:
	//
	// 192.0.2.10
	PrivateIp *string `json:"PrivateIp,omitempty" xml:"PrivateIp,omitempty"`
	// The ID of the elastic IP address (EIP) in NAT mode.
	//
	// example:
	//
	// eip-bp1example
	PublicEipId *string `json:"PublicEipId,omitempty" xml:"PublicEipId,omitempty"`
	// The ID of the configured NAT gateway or public NLB.
	//
	// example:
	//
	// ngw-bp1example
	PublicGatewayId *string `json:"PublicGatewayId,omitempty" xml:"PublicGatewayId,omitempty"`
	// The public network access method, which can be NAT or NLB. Default value: NLB.
	//
	// example:
	//
	// NAT
	PublicGatewayType *string `json:"PublicGatewayType,omitempty" xml:"PublicGatewayType,omitempty"`
	// The verified public network forwarding endpoint, which can be the public IP address of the NAT gateway or the NLB domain name. This is used for troubleshooting.
	//
	// example:
	//
	// sdk.example.com
	PublicIngestEndpoint *string `json:"PublicIngestEndpoint,omitempty" xml:"PublicIngestEndpoint,omitempty"`
	// The effective public network access port, including the automatically allocated port.
	//
	// example:
	//
	// 32097
	PublicIngestPort *int32 `json:"PublicIngestPort,omitempty" xml:"PublicIngestPort,omitempty"`
	// The supplementary description of the public network write status, which can be used to troubleshoot the cause of the not-ready state.
	//
	// example:
	//
	// Listener is being prepared
	PublicIngestReason *string `json:"PublicIngestReason,omitempty" xml:"PublicIngestReason,omitempty"`
	// The public network write status. Valid values: Disabled, Pending, Invalid, and Ready.
	//
	// example:
	//
	// Ready
	PublicIngestStatus *string `json:"PublicIngestStatus,omitempty" xml:"PublicIngestStatus,omitempty"`
	// The full HTTPS URL for public network access. This is returned only when the public network listener, certificate, source restrictions, and routing are all ready.
	//
	// example:
	//
	// https://sdk.example.com:32097/
	PublicIngestUrl *string `json:"PublicIngestUrl,omitempty" xml:"PublicIngestUrl,omitempty"`
	// The requested public port in the configuration. A value of 0 indicates automatic allocation.
	//
	// example:
	//
	// 32097
	PublicPort *int32 `json:"PublicPort,omitempty" xml:"PublicPort,omitempty"`
	// The ID of the quota used by the instance.
	//
	// example:
	//
	// quota-example01
	QuotaId *string `json:"QuotaId,omitempty" xml:"QuotaId,omitempty"`
	// The configuration version of the instance. Obtain the latest value from the details before writing.
	//
	// example:
	//
	// 3
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// The listening port of the Dashboard SDK container. Default value: 8197.
	//
	// example:
	//
	// 8197
	SdkPort *int32 `json:"SdkPort,omitempty" xml:"SdkPort,omitempty"`
	// The SDK service name. Default value: Dashboard SDK.
	//
	// example:
	//
	// Dashboard SDK
	SdkServiceName *string `json:"SdkServiceName,omitempty" xml:"SdkServiceName,omitempty"`
	// The ID of the security group used by the instance.
	//
	// example:
	//
	// sg-bp1example
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The current lifecycle status of the instance.
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the vSwitch used by the instance.
	//
	// example:
	//
	// vsw-bp1example
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The private DNS write URL for the Dashboard SDK. This is returned when the instance is running and the private DNS is ready, allowing SDKs in the user VPC to write data.
	//
	// example:
	//
	// http://pdb0123456789abc-sdk.pai.internal:8197
	VpcDomainIngestUrl *string `json:"VpcDomainIngestUrl,omitempty" xml:"VpcDomainIngestUrl,omitempty"`
	// The ID of the virtual private cloud (VPC) to which the instance belongs.
	//
	// example:
	//
	// vpc-bp1example
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The full HTTPS URL for VPC SDK write access.
	//
	// example:
	//
	// https://sdk-internal.example.com/
	VpcIngestUrl *string `json:"VpcIngestUrl,omitempty" xml:"VpcIngestUrl,omitempty"`
	// The backend port of the PAI web proxy, which is not exposed to training clients.
	//
	// example:
	//
	// 8196
	WebPort *int32 `json:"WebPort,omitempty" xml:"WebPort,omitempty"`
	// The web URL that requires PAI logon and workspace authorization.
	//
	// example:
	//
	// https://dashboard.example.com/
	WebUrl *string `json:"WebUrl,omitempty" xml:"WebUrl,omitempty"`
	// The ID of the workspace to which the instance belongs.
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
