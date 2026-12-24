// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVirusScanOnceTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateVirusScanOnceTaskRequest
	GetClientToken() *string
	SetDryRun(v bool) *CreateVirusScanOnceTaskRequest
	GetDryRun() *bool
	SetParam(v string) *CreateVirusScanOnceTaskRequest
	GetParam() *string
	SetResourceDirectoryAccountId(v int64) *CreateVirusScanOnceTaskRequest
	GetResourceDirectoryAccountId() *int64
	SetScanPath(v []*string) *CreateVirusScanOnceTaskRequest
	GetScanPath() []*string
	SetScanType(v string) *CreateVirusScanOnceTaskRequest
	GetScanType() *string
	SetSelectionKey(v string) *CreateVirusScanOnceTaskRequest
	GetSelectionKey() *string
}

type CreateVirusScanOnceTaskRequest struct {
	// The client token that is used to ensure the idempotence of the request. Different requests must use different tokens. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 02fb3da4-130e-11e9-8e44-0016e04115b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run on this request. A value of true indicates that only the request is checked and no actual operation is performed. A value of false indicates that the request is normally executed. Default value: false.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The extended information field:
	//
	// - **additionType**: extended scan type
	//
	// example:
	//
	// {\"additionType\":[\"SCAN_MEMORY\"]}
	Param *string `json:"Param,omitempty" xml:"Param,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The scan path information required for a custom scan.
	ScanPath []*string `json:"ScanPath,omitempty" xml:"ScanPath,omitempty" type:"Repeated"`
	// The scan type of the virus scan. Valid values:
	//
	// - **system**: system scan
	//
	// - **user**: custom scan
	//
	// example:
	//
	// system
	ScanType *string `json:"ScanType,omitempty" xml:"ScanType,omitempty"`
	// The key that stores the asset information.
	//
	// > You can call the [GetAssetSelectionConfig](~~GetAssetSelectionConfig~~) operation to obtain this parameter.
	//
	// > Note: This parameter is actually required. If it is not provided, the operation returns a param_error (HTTP 400) with the error message \"selectionKey can not be null\".
	//
	// example:
	//
	// 845de1ec-4b08-42e1-b564-31321e48xxxx
	SelectionKey *string `json:"SelectionKey,omitempty" xml:"SelectionKey,omitempty"`
}

func (s CreateVirusScanOnceTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateVirusScanOnceTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateVirusScanOnceTaskRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateVirusScanOnceTaskRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateVirusScanOnceTaskRequest) GetParam() *string {
	return s.Param
}

func (s *CreateVirusScanOnceTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateVirusScanOnceTaskRequest) GetScanPath() []*string {
	return s.ScanPath
}

func (s *CreateVirusScanOnceTaskRequest) GetScanType() *string {
	return s.ScanType
}

func (s *CreateVirusScanOnceTaskRequest) GetSelectionKey() *string {
	return s.SelectionKey
}

func (s *CreateVirusScanOnceTaskRequest) SetClientToken(v string) *CreateVirusScanOnceTaskRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateVirusScanOnceTaskRequest) SetDryRun(v bool) *CreateVirusScanOnceTaskRequest {
	s.DryRun = &v
	return s
}

func (s *CreateVirusScanOnceTaskRequest) SetParam(v string) *CreateVirusScanOnceTaskRequest {
	s.Param = &v
	return s
}

func (s *CreateVirusScanOnceTaskRequest) SetResourceDirectoryAccountId(v int64) *CreateVirusScanOnceTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateVirusScanOnceTaskRequest) SetScanPath(v []*string) *CreateVirusScanOnceTaskRequest {
	s.ScanPath = v
	return s
}

func (s *CreateVirusScanOnceTaskRequest) SetScanType(v string) *CreateVirusScanOnceTaskRequest {
	s.ScanType = &v
	return s
}

func (s *CreateVirusScanOnceTaskRequest) SetSelectionKey(v string) *CreateVirusScanOnceTaskRequest {
	s.SelectionKey = &v
	return s
}

func (s *CreateVirusScanOnceTaskRequest) Validate() error {
	return dara.Validate(s)
}
