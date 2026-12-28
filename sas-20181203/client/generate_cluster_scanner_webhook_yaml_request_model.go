// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateClusterScannerWebhookYamlRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *GenerateClusterScannerWebhookYamlRequest
	GetClusterId() *string
	SetResourceDirectoryAccountId(v int64) *GenerateClusterScannerWebhookYamlRequest
	GetResourceDirectoryAccountId() *int64
	SetWebhookOpen(v int32) *GenerateClusterScannerWebhookYamlRequest
	GetWebhookOpen() *int32
}

type GenerateClusterScannerWebhookYamlRequest struct {
	// The ID of the container cluster.
	//
	// > You can invoke the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain this parameter from the ClusterId field.
	//
	// > Note: This parameter only supports the ClusterId of container service ACK clusters. Self-managed Kubernetes clusters or clusters registered by using the GenerateK8sAccessInfo operation are not supported by this operation. You can invoke the DescribeContainerServiceK8sClusters operation to query active ACK clusters.
	//
	// This parameter is required.
	//
	// example:
	//
	// c3aaf6c8085f84791882eef200cd2****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies whether the incremental scan switch is enabled. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 1
	WebhookOpen *int32 `json:"WebhookOpen,omitempty" xml:"WebhookOpen,omitempty"`
}

func (s GenerateClusterScannerWebhookYamlRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateClusterScannerWebhookYamlRequest) GoString() string {
	return s.String()
}

func (s *GenerateClusterScannerWebhookYamlRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *GenerateClusterScannerWebhookYamlRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GenerateClusterScannerWebhookYamlRequest) GetWebhookOpen() *int32 {
	return s.WebhookOpen
}

func (s *GenerateClusterScannerWebhookYamlRequest) SetClusterId(v string) *GenerateClusterScannerWebhookYamlRequest {
	s.ClusterId = &v
	return s
}

func (s *GenerateClusterScannerWebhookYamlRequest) SetResourceDirectoryAccountId(v int64) *GenerateClusterScannerWebhookYamlRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GenerateClusterScannerWebhookYamlRequest) SetWebhookOpen(v int32) *GenerateClusterScannerWebhookYamlRequest {
	s.WebhookOpen = &v
	return s
}

func (s *GenerateClusterScannerWebhookYamlRequest) Validate() error {
	return dara.Validate(s)
}
