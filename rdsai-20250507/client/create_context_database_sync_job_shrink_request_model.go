// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateContextDatabaseSyncJobShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateContextDatabaseSyncJobShrinkRequest
	GetClientToken() *string
	SetCustomMetadataMappingShrink(v string) *CreateContextDatabaseSyncJobShrinkRequest
	GetCustomMetadataMappingShrink() *string
	SetFiltersShrink(v string) *CreateContextDatabaseSyncJobShrinkRequest
	GetFiltersShrink() *string
	SetJobConfigShrink(v string) *CreateContextDatabaseSyncJobShrinkRequest
	GetJobConfigShrink() *string
	SetKnowledgeBaseId(v string) *CreateContextDatabaseSyncJobShrinkRequest
	GetKnowledgeBaseId() *string
	SetName(v string) *CreateContextDatabaseSyncJobShrinkRequest
	GetName() *string
	SetSourceId(v string) *CreateContextDatabaseSyncJobShrinkRequest
	GetSourceId() *string
	SetTargetId(v string) *CreateContextDatabaseSyncJobShrinkRequest
	GetTargetId() *string
	SetTargetKnowledgeBaseId(v string) *CreateContextDatabaseSyncJobShrinkRequest
	GetTargetKnowledgeBaseId() *string
	SetTargetKnowledgeBaseName(v string) *CreateContextDatabaseSyncJobShrinkRequest
	GetTargetKnowledgeBaseName() *string
	SetWorkspaceId(v string) *CreateContextDatabaseSyncJobShrinkRequest
	GetWorkspaceId() *string
}

type CreateContextDatabaseSyncJobShrinkRequest struct {
	// The idempotence token.
	//
	// example:
	//
	// sync-connection-20260923-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The task-level custom metadata mapping, which is an optional JSON object. The key is the metadata field name of the written document, and the value is {"from": "<source field>"}, indicating that the metadata field takes the corresponding attribute of the source document. Constants or arrays are not supported. Currently referable source fields include source.title (title), source.origin (source platform), source.sourceCreatedAt (source creation time), and source.sourceUpdatedAt (source update time), subject to the fields actually declared by the source plugin. A maximum of 32 keys are allowed, and the key length cannot exceed 64 characters. System-reserved keys (source_type, content_hash, snapshot_id, toc_path, source_url) cannot be used. The custom mapping takes effect after being merged with the source default mapping, and the custom mapping prevails for the same key. The final effective complete mapping can be viewed through the MetadataMapping returned by the query API. If the mapping is invalid, InvalidParameter is returned.
	//
	// example:
	//
	// {"Document title":{"from":"source.title"}}
	CustomMetadataMappingShrink *string `json:"CustomMetadataMapping,omitempty" xml:"CustomMetadataMapping,omitempty"`
	// The filter conditions.
	//
	// example:
	//
	// {"include":["/R&D documents/**"],"exclude":["/Archived documents/**"],"excludedDocumentIds":[],"sizeLimit":2147483648,"typeAllowlist":["docx","pdf"]}
	FiltersShrink *string `json:"Filters,omitempty" xml:"Filters,omitempty"`
	// The task configuration, which is an optional JSON object. Currently, only the nodeSync (source directory node synchronization) field is supported. The structure is {"nodeSync": {"structureMode": ..., "structureConflict": ..., "sourceDeletion": ...}}. All three sub-fields are optional and take default values when omitted. structureMode specifies the directory structure mode. flat (default) does not retain the source directory hierarchy, and documents are written directly to the target knowledge base. source-tree creates a folder hierarchy in the target knowledge base according to the source directory structure and attaches documents, which requires source plugin support. structureConflict specifies the target-side structure conflict policy and takes effect only under source-tree. preserve-user (default) retains the node names or locations modified by the user on the target side without overwriting them with source values. source-wins overwrites the names and locations on the target side based on the source. sourceDeletion specifies the source deletion policy. keep (default) retains the target-side content after the source node is deleted. delete-confirmed synchronously deletes the corresponding content on the target side after confirming that the source node is deleted, which requires source plugin support. If the structure is invalid, contains fields other than nodeSync, the values are out of the optional range, or the source plugin does not support the selected mode, InvalidParameter is returned.
	//
	// example:
	//
	// {"nodeSync":{"structureMode":"source-tree","structureConflict":"preserve-user","sourceDeletion":"keep"}}
	JobConfigShrink *string `json:"JobConfig,omitempty" xml:"JobConfig,omitempty"`
	// The target knowledge base ID.
	//
	// example:
	//
	// kb-as1llqmkol****
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// The name.
	//
	// This parameter is required.
	//
	// example:
	//
	// R&D team document import
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The data source ID, which is a system-generated UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	SourceId *string `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	// The target ID, which is a system-generated UUID.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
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

func (s CreateContextDatabaseSyncJobShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateContextDatabaseSyncJobShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) GetCustomMetadataMappingShrink() *string {
	return s.CustomMetadataMappingShrink
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) GetFiltersShrink() *string {
	return s.FiltersShrink
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) GetJobConfigShrink() *string {
	return s.JobConfigShrink
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) GetTargetId() *string {
	return s.TargetId
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) GetTargetKnowledgeBaseId() *string {
	return s.TargetKnowledgeBaseId
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) GetTargetKnowledgeBaseName() *string {
	return s.TargetKnowledgeBaseName
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) SetClientToken(v string) *CreateContextDatabaseSyncJobShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) SetCustomMetadataMappingShrink(v string) *CreateContextDatabaseSyncJobShrinkRequest {
	s.CustomMetadataMappingShrink = &v
	return s
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) SetFiltersShrink(v string) *CreateContextDatabaseSyncJobShrinkRequest {
	s.FiltersShrink = &v
	return s
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) SetJobConfigShrink(v string) *CreateContextDatabaseSyncJobShrinkRequest {
	s.JobConfigShrink = &v
	return s
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) SetKnowledgeBaseId(v string) *CreateContextDatabaseSyncJobShrinkRequest {
	s.KnowledgeBaseId = &v
	return s
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) SetName(v string) *CreateContextDatabaseSyncJobShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) SetSourceId(v string) *CreateContextDatabaseSyncJobShrinkRequest {
	s.SourceId = &v
	return s
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) SetTargetId(v string) *CreateContextDatabaseSyncJobShrinkRequest {
	s.TargetId = &v
	return s
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) SetTargetKnowledgeBaseId(v string) *CreateContextDatabaseSyncJobShrinkRequest {
	s.TargetKnowledgeBaseId = &v
	return s
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) SetTargetKnowledgeBaseName(v string) *CreateContextDatabaseSyncJobShrinkRequest {
	s.TargetKnowledgeBaseName = &v
	return s
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) SetWorkspaceId(v string) *CreateContextDatabaseSyncJobShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CreateContextDatabaseSyncJobShrinkRequest) Validate() error {
	return dara.Validate(s)
}
