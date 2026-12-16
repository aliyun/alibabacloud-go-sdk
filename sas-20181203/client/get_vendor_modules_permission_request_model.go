// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVendorModulesPermissionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetVendor(v string) *GetVendorModulesPermissionRequest
	GetVendor() *string
}

type GetVendorModulesPermissionRequest struct {
	// The cloud vendor identifier. Required. The value is validated against the vendor enumeration in a case-insensitive manner. If the value is invalid, -101 (InvalidParameter) is returned. Valid values:
	//
	// - **ALIYUN**: Alibaba Cloud
	//
	// - **OUT**: Off-cloud
	//
	// - **IDC**: IDC
	//
	// - **Tencent**: Tencent Cloud
	//
	// - **HUAWEICLOUD**: Huawei Cloud
	//
	// - **Azure**: Microsoft Azure
	//
	// - **IMPORT**: Import
	//
	// - **AWS**: AWS
	//
	// - **TRIPARTITE**: Third-party
	//
	// - **SAE**: SAE
	//
	// - **PAI**: PAI
	//
	// - **FLINK**: FLINK
	//
	// - **CHAITIN**: Chaitin Technology
	//
	// - **FORTINET**: Fortinet
	//
	// - **THREATBOOK**: ThreatBook
	//
	// - **APACHE**: APACHE
	//
	// - **AWS_S3**: AWS_S3
	//
	// - **SALESFORCE**: SALESFORCE
	//
	// - **LARK**: LARK
	//
	// - **AKAMAI**: AKAMAI
	//
	// - **SERVICENOW**: SERVICENOW
	//
	// - **ATLASSIAN**: ATLASSIAN
	//
	// - **AZURE_BLOB**: AZURE_BLOB
	//
	// - **WIZ**: Wiz
	//
	// - **CROWDSTRIKE**: CROWDSTRIKE
	//
	// - **OPENCTI**: OPENCTI
	//
	// - **ECD**: WUYING Workspace
	//
	// - **WUYING_WORKSTATION_JVS_CLAW**: WUYING Workstation
	//
	// - **BM_LINGJUN**: Lingjun
	//
	// - **SASE_EDR**: SASE_EDR
	//
	// - **ACS**: ACS
	//
	// - **VOLCENGINE**: Volcengine
	//
	// - **RDS_CUSTOM**: RDS Custom
	//
	// - **google**: Google Cloud
	//
	// - **StateCloud**: China Telecom Cloud
	//
	// - **BaiduCloud**: Baidu AI Cloud
	//
	// - **UCloud**: UCloud
	//
	// - **KingsoftCloud**: Kingsoft Cloud
	//
	// - **OracleCloud**: Oracle Cloud
	//
	// - **ALIYUN_ENS**: Alibaba Cloud ENS
	//
	// - **Dify**: Dify
	//
	// - **Bailian**: Model Studio
	//
	// - **PAIAgent**: PAIAgent
	//
	// - **VolcanoCloud**: VolcanoCloud
	//
	// - **OpenClaw**: OpenClaw
	//
	// - **AgentRun**: AgentRun
	//
	// Only vendors configured in the server-side permission configuration (for multi-cloud authorization scenarios) return permission data. For other valid values, Data is empty.
	//
	// This parameter is required.
	//
	// example:
	//
	// google
	Vendor *string `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s GetVendorModulesPermissionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVendorModulesPermissionRequest) GoString() string {
	return s.String()
}

func (s *GetVendorModulesPermissionRequest) GetVendor() *string {
	return s.Vendor
}

func (s *GetVendorModulesPermissionRequest) SetVendor(v string) *GetVendorModulesPermissionRequest {
	s.Vendor = &v
	return s
}

func (s *GetVendorModulesPermissionRequest) Validate() error {
	return dara.Validate(s)
}
