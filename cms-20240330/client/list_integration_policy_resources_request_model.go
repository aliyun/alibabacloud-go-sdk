// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIntegrationPolicyResourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKind(v string) *ListIntegrationPolicyResourcesRequest
	GetKind() *string
	SetLabelSelectors(v map[string]*string) *ListIntegrationPolicyResourcesRequest
	GetLabelSelectors() map[string]*string
	SetNamespace(v string) *ListIntegrationPolicyResourcesRequest
	GetNamespace() *string
}

type ListIntegrationPolicyResourcesRequest struct {
	// The name of the addon release.
	//
	// example:
	//
	// Environment
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The label selector.
	//
	// example:
	//
	// {"app":"cms-exporter"}
	LabelSelectors map[string]*string `json:"labelSelectors,omitempty" xml:"labelSelectors,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// plugin-test-not-delete-default
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
}

func (s ListIntegrationPolicyResourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyResourcesRequest) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyResourcesRequest) GetKind() *string {
	return s.Kind
}

func (s *ListIntegrationPolicyResourcesRequest) GetLabelSelectors() map[string]*string {
	return s.LabelSelectors
}

func (s *ListIntegrationPolicyResourcesRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *ListIntegrationPolicyResourcesRequest) SetKind(v string) *ListIntegrationPolicyResourcesRequest {
	s.Kind = &v
	return s
}

func (s *ListIntegrationPolicyResourcesRequest) SetLabelSelectors(v map[string]*string) *ListIntegrationPolicyResourcesRequest {
	s.LabelSelectors = v
	return s
}

func (s *ListIntegrationPolicyResourcesRequest) SetNamespace(v string) *ListIntegrationPolicyResourcesRequest {
	s.Namespace = &v
	return s
}

func (s *ListIntegrationPolicyResourcesRequest) Validate() error {
	return dara.Validate(s)
}
