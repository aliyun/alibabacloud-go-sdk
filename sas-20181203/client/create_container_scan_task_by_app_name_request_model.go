// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateContainerScanTaskByAppNameRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppNames(v string) *CreateContainerScanTaskByAppNameRequest
	GetAppNames() *string
	SetClusterId(v string) *CreateContainerScanTaskByAppNameRequest
	GetClusterId() *string
	SetLang(v string) *CreateContainerScanTaskByAppNameRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *CreateContainerScanTaskByAppNameRequest
	GetResourceDirectoryAccountId() *int64
}

type CreateContainerScanTaskByAppNameRequest struct {
	// The names of the container applications.
	//
	// example:
	//
	// app-centos-01
	AppNames *string `json:"AppNames,omitempty" xml:"AppNames,omitempty"`
	// The ID of the cluster.
	//
	// example:
	//
	// cfb7a55a81f7246b5ac18845ea79a****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s CreateContainerScanTaskByAppNameRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateContainerScanTaskByAppNameRequest) GoString() string {
	return s.String()
}

func (s *CreateContainerScanTaskByAppNameRequest) GetAppNames() *string {
	return s.AppNames
}

func (s *CreateContainerScanTaskByAppNameRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *CreateContainerScanTaskByAppNameRequest) GetLang() *string {
	return s.Lang
}

func (s *CreateContainerScanTaskByAppNameRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateContainerScanTaskByAppNameRequest) SetAppNames(v string) *CreateContainerScanTaskByAppNameRequest {
	s.AppNames = &v
	return s
}

func (s *CreateContainerScanTaskByAppNameRequest) SetClusterId(v string) *CreateContainerScanTaskByAppNameRequest {
	s.ClusterId = &v
	return s
}

func (s *CreateContainerScanTaskByAppNameRequest) SetLang(v string) *CreateContainerScanTaskByAppNameRequest {
	s.Lang = &v
	return s
}

func (s *CreateContainerScanTaskByAppNameRequest) SetResourceDirectoryAccountId(v int64) *CreateContainerScanTaskByAppNameRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateContainerScanTaskByAppNameRequest) Validate() error {
	return dara.Validate(s)
}
