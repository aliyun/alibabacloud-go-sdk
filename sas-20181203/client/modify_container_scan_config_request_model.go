// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyContainerScanConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppNames(v string) *ModifyContainerScanConfigRequest
	GetAppNames() *string
	SetClusterId(v string) *ModifyContainerScanConfigRequest
	GetClusterId() *string
	SetLang(v string) *ModifyContainerScanConfigRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *ModifyContainerScanConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type ModifyContainerScanConfigRequest struct {
	// The names of the container applications.
	//
	// > Note: This parameter is actually required. If it is not provided, the operation returns error code -101 (HTTP 400) and the error message "illegal parameter, param is appNames".
	//
	// example:
	//
	// [\"logtail-ds\",\"alicloud-monitor-controller\",\"storage-snapshot-manager\"]
	AppNames *string `json:"AppNames,omitempty" xml:"AppNames,omitempty"`
	// The ID of the container cluster.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to query the value of this parameter.
	//
	// > Note: This parameter is actually required. If it is not provided, the operation returns error code -101 (HTTP 400) and the error message "illegal parameter, param is clusterId".
	//
	// example:
	//
	// cfb7a55a81f7246b5ac18845ea79a****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// Sets the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang                       *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ModifyContainerScanConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyContainerScanConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyContainerScanConfigRequest) GetAppNames() *string {
	return s.AppNames
}

func (s *ModifyContainerScanConfigRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *ModifyContainerScanConfigRequest) GetLang() *string {
	return s.Lang
}

func (s *ModifyContainerScanConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyContainerScanConfigRequest) SetAppNames(v string) *ModifyContainerScanConfigRequest {
	s.AppNames = &v
	return s
}

func (s *ModifyContainerScanConfigRequest) SetClusterId(v string) *ModifyContainerScanConfigRequest {
	s.ClusterId = &v
	return s
}

func (s *ModifyContainerScanConfigRequest) SetLang(v string) *ModifyContainerScanConfigRequest {
	s.Lang = &v
	return s
}

func (s *ModifyContainerScanConfigRequest) SetResourceDirectoryAccountId(v int64) *ModifyContainerScanConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyContainerScanConfigRequest) Validate() error {
	return dara.Validate(s)
}
