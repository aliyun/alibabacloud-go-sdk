// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIntegrationPolicyResourcesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKind(v string) *ListIntegrationPolicyResourcesShrinkRequest
	GetKind() *string
	SetLabelSelectorsShrink(v string) *ListIntegrationPolicyResourcesShrinkRequest
	GetLabelSelectorsShrink() *string
	SetNamespace(v string) *ListIntegrationPolicyResourcesShrinkRequest
	GetNamespace() *string
}

type ListIntegrationPolicyResourcesShrinkRequest struct {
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
	LabelSelectorsShrink *string `json:"labelSelectors,omitempty" xml:"labelSelectors,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// plugin-test-not-delete-default
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
}

func (s ListIntegrationPolicyResourcesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIntegrationPolicyResourcesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListIntegrationPolicyResourcesShrinkRequest) GetKind() *string {
	return s.Kind
}

func (s *ListIntegrationPolicyResourcesShrinkRequest) GetLabelSelectorsShrink() *string {
	return s.LabelSelectorsShrink
}

func (s *ListIntegrationPolicyResourcesShrinkRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *ListIntegrationPolicyResourcesShrinkRequest) SetKind(v string) *ListIntegrationPolicyResourcesShrinkRequest {
	s.Kind = &v
	return s
}

func (s *ListIntegrationPolicyResourcesShrinkRequest) SetLabelSelectorsShrink(v string) *ListIntegrationPolicyResourcesShrinkRequest {
	s.LabelSelectorsShrink = &v
	return s
}

func (s *ListIntegrationPolicyResourcesShrinkRequest) SetNamespace(v string) *ListIntegrationPolicyResourcesShrinkRequest {
	s.Namespace = &v
	return s
}

func (s *ListIntegrationPolicyResourcesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
