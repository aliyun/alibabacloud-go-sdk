// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSinkAgentMQKnowledgeBaseParameters interface {
	dara.Model
	String() string
	GoString() string
	SetCatalog(v string) *SinkAgentMQKnowledgeBaseParameters
	GetCatalog() *string
	SetKnowledgeBaseId(v string) *SinkAgentMQKnowledgeBaseParameters
	GetKnowledgeBaseId() *string
	SetKnowledgeBaseName(v string) *SinkAgentMQKnowledgeBaseParameters
	GetKnowledgeBaseName() *string
	SetNamespace(v string) *SinkAgentMQKnowledgeBaseParameters
	GetNamespace() *string
	SetRoleName(v string) *SinkAgentMQKnowledgeBaseParameters
	GetRoleName() *string
}

type SinkAgentMQKnowledgeBaseParameters struct {
	// The AgentMQ data catalog to which the destination knowledge base belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// my_catalog
	Catalog *string `json:"Catalog,omitempty" xml:"Catalog,omitempty"`
	// The knowledge base ID returned by AgentMQ, which must correspond to the specified catalog, namespace, and knowledge base name.
	//
	// This parameter is required.
	//
	// example:
	//
	// kb-0123456789abcdef
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// The name of the AgentMQ knowledge base in the specified namespace.
	//
	// This parameter is required.
	//
	// example:
	//
	// my-knowledge-base
	KnowledgeBaseName *string `json:"KnowledgeBaseName,omitempty" xml:"KnowledgeBaseName,omitempty"`
	// The namespace to which the destination knowledge base belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// my_namespace
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The name of the RAM role that authorizes EventBridge to write to the destination knowledge base.
	//
	// This parameter is required.
	//
	// example:
	//
	// EventBridgeInvokeAgentMQRole
	RoleName *string `json:"RoleName,omitempty" xml:"RoleName,omitempty"`
}

func (s SinkAgentMQKnowledgeBaseParameters) String() string {
	return dara.Prettify(s)
}

func (s SinkAgentMQKnowledgeBaseParameters) GoString() string {
	return s.String()
}

func (s *SinkAgentMQKnowledgeBaseParameters) GetCatalog() *string {
	return s.Catalog
}

func (s *SinkAgentMQKnowledgeBaseParameters) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *SinkAgentMQKnowledgeBaseParameters) GetKnowledgeBaseName() *string {
	return s.KnowledgeBaseName
}

func (s *SinkAgentMQKnowledgeBaseParameters) GetNamespace() *string {
	return s.Namespace
}

func (s *SinkAgentMQKnowledgeBaseParameters) GetRoleName() *string {
	return s.RoleName
}

func (s *SinkAgentMQKnowledgeBaseParameters) SetCatalog(v string) *SinkAgentMQKnowledgeBaseParameters {
	s.Catalog = &v
	return s
}

func (s *SinkAgentMQKnowledgeBaseParameters) SetKnowledgeBaseId(v string) *SinkAgentMQKnowledgeBaseParameters {
	s.KnowledgeBaseId = &v
	return s
}

func (s *SinkAgentMQKnowledgeBaseParameters) SetKnowledgeBaseName(v string) *SinkAgentMQKnowledgeBaseParameters {
	s.KnowledgeBaseName = &v
	return s
}

func (s *SinkAgentMQKnowledgeBaseParameters) SetNamespace(v string) *SinkAgentMQKnowledgeBaseParameters {
	s.Namespace = &v
	return s
}

func (s *SinkAgentMQKnowledgeBaseParameters) SetRoleName(v string) *SinkAgentMQKnowledgeBaseParameters {
	s.RoleName = &v
	return s
}

func (s *SinkAgentMQKnowledgeBaseParameters) Validate() error {
	return dara.Validate(s)
}
