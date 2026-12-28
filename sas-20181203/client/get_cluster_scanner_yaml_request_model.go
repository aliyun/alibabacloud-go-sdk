// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetClusterScannerYamlRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *GetClusterScannerYamlRequest
	GetClusterId() *string
	SetResourceDirectoryAccountId(v int64) *GetClusterScannerYamlRequest
	GetResourceDirectoryAccountId() *int64
}

type GetClusterScannerYamlRequest struct {
	// The ID of the container cluster.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// cd49575861a3044d49c954e4b3911****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetClusterScannerYamlRequest) String() string {
	return dara.Prettify(s)
}

func (s GetClusterScannerYamlRequest) GoString() string {
	return s.String()
}

func (s *GetClusterScannerYamlRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *GetClusterScannerYamlRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetClusterScannerYamlRequest) SetClusterId(v string) *GetClusterScannerYamlRequest {
	s.ClusterId = &v
	return s
}

func (s *GetClusterScannerYamlRequest) SetResourceDirectoryAccountId(v int64) *GetClusterScannerYamlRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetClusterScannerYamlRequest) Validate() error {
	return dara.Validate(s)
}
