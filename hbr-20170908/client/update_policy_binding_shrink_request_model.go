// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePolicyBindingShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdvancedOptionsShrink(v string) *UpdatePolicyBindingShrinkRequest
	GetAdvancedOptionsShrink() *string
	SetDataSourceId(v string) *UpdatePolicyBindingShrinkRequest
	GetDataSourceId() *string
	SetDisabled(v bool) *UpdatePolicyBindingShrinkRequest
	GetDisabled() *bool
	SetExclude(v string) *UpdatePolicyBindingShrinkRequest
	GetExclude() *string
	SetInclude(v string) *UpdatePolicyBindingShrinkRequest
	GetInclude() *string
	SetPolicyBindingDescription(v string) *UpdatePolicyBindingShrinkRequest
	GetPolicyBindingDescription() *string
	SetPolicyId(v string) *UpdatePolicyBindingShrinkRequest
	GetPolicyId() *string
	SetSource(v string) *UpdatePolicyBindingShrinkRequest
	GetSource() *string
	SetSourceType(v string) *UpdatePolicyBindingShrinkRequest
	GetSourceType() *string
	SetSpeedLimit(v string) *UpdatePolicyBindingShrinkRequest
	GetSpeedLimit() *string
}

type UpdatePolicyBindingShrinkRequest struct {
	// The advanced options.
	AdvancedOptionsShrink *string `json:"AdvancedOptions,omitempty" xml:"AdvancedOptions,omitempty"`
	// The data source ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// i-bp1************dtv
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// Specifies whether the policy is suspended for the data source. Valid values:
	//
	// - true: Suspended.
	//
	// - false: Not suspended.
	//
	// example:
	//
	// true
	Disabled *bool `json:"Disabled,omitempty" xml:"Disabled,omitempty"`
	// The file types to back up. This parameter is available when **SourceType*	- is set to **ECS_FILE**, **File**, **NAS**, **COMMON_NAS**, **COMMON_FILE_SYSTEM**, or **CPFS**. All files of the specified types are backed up. The value can be up to 255 characters in length.
	//
	// example:
	//
	// [\"*.doc\",\"*.xltm\"]
	Exclude *string `json:"Exclude,omitempty" xml:"Exclude,omitempty"`
	// The file types to back up. This parameter is available when **SourceType*	- is set to **ECS_FILE**, **File**, **NAS**, **COMMON_NAS**, **COMMON_FILE_SYSTEM**, or **CPFS**. All files of the specified types are backed up. The value can be up to 255 characters in length.
	//
	// example:
	//
	// [\"*.doc\",\"*.xltm\"]
	Include *string `json:"Include,omitempty" xml:"Include,omitempty"`
	// The description of the policy binding.
	//
	// example:
	//
	// po-000************5xx-i-2ze************nw4
	PolicyBindingDescription *string `json:"PolicyBindingDescription,omitempty" xml:"PolicyBindingDescription,omitempty"`
	// The policy ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// po-000************ky9
	PolicyId *string `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The source path or object to back up. The meaning varies based on the value of SourceType.
	//
	// - **OSS**: The prefix to back up. If not specified, the entire root directory of the bucket is backed up. Only a single prefix is supported. To back up objects with the data prefix, enter data instead of /data.
	//
	// - **ECS_FILE**: The file directories to back up. If not specified, all directories are backed up. Multiple directories can be specified at the same time. To back up files in the /a and /b directories, enter ["/a", "/b"].
	//
	// - **File**: The file directories to back up. If not specified, all directories are backed up. Multiple directories can be specified at the same time. To back up files in the /a and /b directories, enter ["/a", "/b"].
	//
	// - **COMMON_FILE_SYSTEM**: Required. The backup paths. Multiple paths can be specified at the same time. To back up the /a and /b paths, enter ["/a", "/b"]. To back up the root path, enter ["/"].
	//
	// - **COMMON_NAS**: Required. The backup path. Only a single path is supported. To back up the /a path, enter ["/a"]. To back up the root path, enter ["/"].
	//
	// - **NAS**: Required. The backup path. Only a single path is supported. To back up the /a path, enter /a. To back up the root path, enter /.
	//
	// - **OTS**: The data tables to back up. If not specified, all data tables are backed up. Multiple data tables can be specified at the same time. To back up data table a and data table b, enter ["a", "b"].
	//
	// - **CPFS**: Required. The backup paths. Multiple paths can be specified at the same time. To back up the /a and /b paths, enter ["/a", "/b"]. To back up the root path, enter ["/"].
	//
	// example:
	//
	// /src
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The data source type. Valid values:
	//
	// - **UDM_ECS**: ECS instance backup.
	//
	// - **OSS**: OSS backup.
	//
	// - **NAS**: Alibaba Cloud NAS backup.
	//
	// - **COMMON_NAS**: On-premises NAS backup.
	//
	// - **ECS_FILE**: ECS File Backup Standard Edition.
	//
	// - **File**: On-premises file backup.
	//
	// - **COMMON_FILE_SYSTEM**: CPFS agent-based backup.
	//
	// - **OTS**: Tablestore backup.
	//
	// - **CPFS**: CPFS agentless backup.
	//
	// This parameter is required.
	//
	// example:
	//
	// UDM_ECS
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The backup traffic throttling. This parameter is required when **SourceType*	- is set to **ECS_FILE*	- or **File**. The format is `{start}{end}{bandwidth}`. Multiple traffic throttling configurations are separated by commas, and the configured time periods cannot overlap.
	//
	// - **start**: The start hour.
	//
	// - **end**: The end hour.
	//
	// - **bandwidth**: The bandwidth limit. Unit: KB/s.
	//
	// example:
	//
	// 0:24:5120
	SpeedLimit *string `json:"SpeedLimit,omitempty" xml:"SpeedLimit,omitempty"`
}

func (s UpdatePolicyBindingShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePolicyBindingShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdatePolicyBindingShrinkRequest) GetAdvancedOptionsShrink() *string {
	return s.AdvancedOptionsShrink
}

func (s *UpdatePolicyBindingShrinkRequest) GetDataSourceId() *string {
	return s.DataSourceId
}

func (s *UpdatePolicyBindingShrinkRequest) GetDisabled() *bool {
	return s.Disabled
}

func (s *UpdatePolicyBindingShrinkRequest) GetExclude() *string {
	return s.Exclude
}

func (s *UpdatePolicyBindingShrinkRequest) GetInclude() *string {
	return s.Include
}

func (s *UpdatePolicyBindingShrinkRequest) GetPolicyBindingDescription() *string {
	return s.PolicyBindingDescription
}

func (s *UpdatePolicyBindingShrinkRequest) GetPolicyId() *string {
	return s.PolicyId
}

func (s *UpdatePolicyBindingShrinkRequest) GetSource() *string {
	return s.Source
}

func (s *UpdatePolicyBindingShrinkRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *UpdatePolicyBindingShrinkRequest) GetSpeedLimit() *string {
	return s.SpeedLimit
}

func (s *UpdatePolicyBindingShrinkRequest) SetAdvancedOptionsShrink(v string) *UpdatePolicyBindingShrinkRequest {
	s.AdvancedOptionsShrink = &v
	return s
}

func (s *UpdatePolicyBindingShrinkRequest) SetDataSourceId(v string) *UpdatePolicyBindingShrinkRequest {
	s.DataSourceId = &v
	return s
}

func (s *UpdatePolicyBindingShrinkRequest) SetDisabled(v bool) *UpdatePolicyBindingShrinkRequest {
	s.Disabled = &v
	return s
}

func (s *UpdatePolicyBindingShrinkRequest) SetExclude(v string) *UpdatePolicyBindingShrinkRequest {
	s.Exclude = &v
	return s
}

func (s *UpdatePolicyBindingShrinkRequest) SetInclude(v string) *UpdatePolicyBindingShrinkRequest {
	s.Include = &v
	return s
}

func (s *UpdatePolicyBindingShrinkRequest) SetPolicyBindingDescription(v string) *UpdatePolicyBindingShrinkRequest {
	s.PolicyBindingDescription = &v
	return s
}

func (s *UpdatePolicyBindingShrinkRequest) SetPolicyId(v string) *UpdatePolicyBindingShrinkRequest {
	s.PolicyId = &v
	return s
}

func (s *UpdatePolicyBindingShrinkRequest) SetSource(v string) *UpdatePolicyBindingShrinkRequest {
	s.Source = &v
	return s
}

func (s *UpdatePolicyBindingShrinkRequest) SetSourceType(v string) *UpdatePolicyBindingShrinkRequest {
	s.SourceType = &v
	return s
}

func (s *UpdatePolicyBindingShrinkRequest) SetSpeedLimit(v string) *UpdatePolicyBindingShrinkRequest {
	s.SpeedLimit = &v
	return s
}

func (s *UpdatePolicyBindingShrinkRequest) Validate() error {
	return dara.Validate(s)
}
