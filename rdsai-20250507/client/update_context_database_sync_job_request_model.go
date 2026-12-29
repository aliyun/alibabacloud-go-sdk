// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateContextDatabaseSyncJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateContextDatabaseSyncJobRequest
	GetClientToken() *string
	SetCustomMetadataMapping(v map[string]interface{}) *UpdateContextDatabaseSyncJobRequest
	GetCustomMetadataMapping() map[string]interface{}
	SetEnabled(v bool) *UpdateContextDatabaseSyncJobRequest
	GetEnabled() *bool
	SetFilters(v map[string]interface{}) *UpdateContextDatabaseSyncJobRequest
	GetFilters() map[string]interface{}
	SetJobConfig(v map[string]interface{}) *UpdateContextDatabaseSyncJobRequest
	GetJobConfig() map[string]interface{}
	SetJobId(v string) *UpdateContextDatabaseSyncJobRequest
	GetJobId() *string
	SetName(v string) *UpdateContextDatabaseSyncJobRequest
	GetName() *string
	SetTargetKnowledgeBaseId(v string) *UpdateContextDatabaseSyncJobRequest
	GetTargetKnowledgeBaseId() *string
	SetTargetKnowledgeBaseName(v string) *UpdateContextDatabaseSyncJobRequest
	GetTargetKnowledgeBaseName() *string
	SetWorkspaceId(v string) *UpdateContextDatabaseSyncJobRequest
	GetWorkspaceId() *string
}

type UpdateContextDatabaseSyncJobRequest struct {
	// The idempotence token.
	//
	// example:
	//
	// sync-connection-20260923-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The task-level custom metadata mapping, which is an optional JSON object. The key is the metadata field name of the written document, and the value is {"from": "<source field>"}, which indicates that the metadata field takes the corresponding attribute of the source document. Constants or arrays are not supported. Currently supported source fields: source.title (title), source.origin (source platform), source.sourceCreatedAt (source creation time), and source.sourceUpdatedAt (source update time). The actual available fields are subject to the source plugin. A maximum of 32 keys are allowed, and the key length cannot exceed 64 characters. System reserved keys (source_type, content_hash, snapshot_id, toc_path, and source_url) cannot be used. The custom mapping takes effect after it is merged with the default source mapping. For the same key, the custom mapping prevails. You can view the final effective complete mapping through the MetadataMapping returned by the query API operation. If it is invalid, InvalidParameter is returned.
	//
	// example:
	//
	// {"Document title":{"from":"source.title"}}
	CustomMetadataMapping map[string]interface{} `json:"CustomMetadataMapping,omitempty" xml:"CustomMetadataMapping,omitempty"`
	// Specifies whether the task is enabled.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The filter conditions.
	//
	// example:
	//
	// {"include":["/R&D documents/**"],"exclude":["/Archived documents/**"],"excludedDocumentIds":[],"sizeLimit":2147483648,"typeAllowlist":["docx","pdf"]}
	Filters map[string]interface{} `json:"Filters,omitempty" xml:"Filters,omitempty"`
	// The task configuration, which is an optional JSON object. Currently, only the nodeSync (source directory node synchronization) field is supported. The structure is {"nodeSync": {"structureMode": ..., "structureConflict": ..., "sourceDeletion": ...}}. All three sub-fields are optional and take default values when omitted. structureMode: the directory structure mode. flat (default) does not retain the source directory hierarchy, and documents are directly written to the destination knowledge base. source-tree creates a folder hierarchy in the destination knowledge base according to the source directory structure and attaches documents, which requires source plugin support. structureConflict: the structure conflict policy on the destination side, which takes effect only under source-tree. preserve-user (default) retains the node names or locations modified by users on the destination side and does not overwrite them with source values. source-wins overwrites the names and locations on the destination side based on the source. sourceDeletion: the source deletion policy. keep (default) retains the content on the destination side after the source node is deleted. delete-confirmed synchronously deletes the corresponding content on the destination side after confirming that the source node is deleted, which requires source plugin support. If the structure is invalid, contains fields other than nodeSync, the value is not within the valid range, or the source plugin does not support the selected mode, InvalidParameter is returned.
	//
	// example:
	//
	// {"nodeSync":{"structureMode":"source-tree","structureConflict":"preserve-user","sourceDeletion":"keep"}}
	JobConfig map[string]interface{} `json:"JobConfig,omitempty" xml:"JobConfig,omitempty"`
	// The task ID, which is a system-generated UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The name.
	//
	// example:
	//
	// R&D team document import
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The target knowledge base ID.
	//
	// example:
	//
	// id-001
	TargetKnowledgeBaseId *string `json:"TargetKnowledgeBaseId,omitempty" xml:"TargetKnowledgeBaseId,omitempty"`
	// The target knowledge base name.
	//
	// example:
	//
	// Sample name
	TargetKnowledgeBaseName *string `json:"TargetKnowledgeBaseName,omitempty" xml:"TargetKnowledgeBaseName,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-as1llqmkol****
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s UpdateContextDatabaseSyncJobRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateContextDatabaseSyncJobRequest) GoString() string {
	return s.String()
}

func (s *UpdateContextDatabaseSyncJobRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateContextDatabaseSyncJobRequest) GetCustomMetadataMapping() map[string]interface{} {
	return s.CustomMetadataMapping
}

func (s *UpdateContextDatabaseSyncJobRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateContextDatabaseSyncJobRequest) GetFilters() map[string]interface{} {
	return s.Filters
}

func (s *UpdateContextDatabaseSyncJobRequest) GetJobConfig() map[string]interface{} {
	return s.JobConfig
}

func (s *UpdateContextDatabaseSyncJobRequest) GetJobId() *string {
	return s.JobId
}

func (s *UpdateContextDatabaseSyncJobRequest) GetName() *string {
	return s.Name
}

func (s *UpdateContextDatabaseSyncJobRequest) GetTargetKnowledgeBaseId() *string {
	return s.TargetKnowledgeBaseId
}

func (s *UpdateContextDatabaseSyncJobRequest) GetTargetKnowledgeBaseName() *string {
	return s.TargetKnowledgeBaseName
}

func (s *UpdateContextDatabaseSyncJobRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateContextDatabaseSyncJobRequest) SetClientToken(v string) *UpdateContextDatabaseSyncJobRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateContextDatabaseSyncJobRequest) SetCustomMetadataMapping(v map[string]interface{}) *UpdateContextDatabaseSyncJobRequest {
	s.CustomMetadataMapping = v
	return s
}

func (s *UpdateContextDatabaseSyncJobRequest) SetEnabled(v bool) *UpdateContextDatabaseSyncJobRequest {
	s.Enabled = &v
	return s
}

func (s *UpdateContextDatabaseSyncJobRequest) SetFilters(v map[string]interface{}) *UpdateContextDatabaseSyncJobRequest {
	s.Filters = v
	return s
}

func (s *UpdateContextDatabaseSyncJobRequest) SetJobConfig(v map[string]interface{}) *UpdateContextDatabaseSyncJobRequest {
	s.JobConfig = v
	return s
}

func (s *UpdateContextDatabaseSyncJobRequest) SetJobId(v string) *UpdateContextDatabaseSyncJobRequest {
	s.JobId = &v
	return s
}

func (s *UpdateContextDatabaseSyncJobRequest) SetName(v string) *UpdateContextDatabaseSyncJobRequest {
	s.Name = &v
	return s
}

func (s *UpdateContextDatabaseSyncJobRequest) SetTargetKnowledgeBaseId(v string) *UpdateContextDatabaseSyncJobRequest {
	s.TargetKnowledgeBaseId = &v
	return s
}

func (s *UpdateContextDatabaseSyncJobRequest) SetTargetKnowledgeBaseName(v string) *UpdateContextDatabaseSyncJobRequest {
	s.TargetKnowledgeBaseName = &v
	return s
}

func (s *UpdateContextDatabaseSyncJobRequest) SetWorkspaceId(v string) *UpdateContextDatabaseSyncJobRequest {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateContextDatabaseSyncJobRequest) Validate() error {
	return dara.Validate(s)
}
