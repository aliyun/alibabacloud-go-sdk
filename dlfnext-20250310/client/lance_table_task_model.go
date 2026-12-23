// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLanceTableTask interface {
	dara.Model
	String() string
	GoString() string
	SetBranch(v string) *LanceTableTask
	GetBranch() *string
	SetCatalogId(v string) *LanceTableTask
	GetCatalogId() *string
	SetCompactEnabled(v bool) *LanceTableTask
	GetCompactEnabled() *bool
	SetConfig(v map[string]*string) *LanceTableTask
	GetConfig() map[string]*string
	SetConfigVersion(v int64) *LanceTableTask
	GetConfigVersion() *int64
	SetDeploymentId(v string) *LanceTableTask
	GetDeploymentId() *string
	SetDue(v bool) *LanceTableTask
	GetDue() *bool
	SetIndexEnabled(v bool) *LanceTableTask
	GetIndexEnabled() *bool
	SetIntervalSeconds(v int32) *LanceTableTask
	GetIntervalSeconds() *int32
	SetNamespaceName(v string) *LanceTableTask
	GetNamespaceName() *string
	SetNextRunAt(v int64) *LanceTableTask
	GetNextRunAt() *int64
	SetStatus(v string) *LanceTableTask
	GetStatus() *string
	SetTableName(v string) *LanceTableTask
	GetTableName() *string
	SetTableUri(v string) *LanceTableTask
	GetTableUri() *string
	SetUpdatedAt(v int64) *LanceTableTask
	GetUpdatedAt() *int64
}

type LanceTableTask struct {
	// example:
	//
	// regression/child
	Branch *string `json:"branch,omitempty" xml:"branch,omitempty"`
	// example:
	//
	// clg-lance-0123456789abcdef0123456789abcdef
	CatalogId      *string `json:"catalogId,omitempty" xml:"catalogId,omitempty"`
	CompactEnabled *bool   `json:"compactEnabled,omitempty" xml:"compactEnabled,omitempty"`
	// JSON object，键和值均为字符串；未配置时返回空对象 {}。
	Config map[string]*string `json:"config,omitempty" xml:"config,omitempty"`
	// example:
	//
	// 1
	ConfigVersion *int64 `json:"configVersion,omitempty" xml:"configVersion,omitempty"`
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	DeploymentId *string `json:"deploymentId,omitempty" xml:"deploymentId,omitempty"`
	Due          *bool   `json:"due,omitempty" xml:"due,omitempty"`
	IndexEnabled *bool   `json:"indexEnabled,omitempty" xml:"indexEnabled,omitempty"`
	// example:
	//
	// 3600
	IntervalSeconds *int32 `json:"intervalSeconds,omitempty" xml:"intervalSeconds,omitempty"`
	// example:
	//
	// default
	NamespaceName *string `json:"namespaceName,omitempty" xml:"namespaceName,omitempty"`
	// example:
	//
	// 1704070800000
	NextRunAt *int64 `json:"nextRunAt,omitempty" xml:"nextRunAt,omitempty"`
	// example:
	//
	// RUNNING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// example:
	//
	// documents
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
	// example:
	//
	// oss://example-bucket/path/documents.lance
	TableUri *string `json:"tableUri,omitempty" xml:"tableUri,omitempty"`
	// example:
	//
	// 1704067200000
	UpdatedAt *int64 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s LanceTableTask) String() string {
	return dara.Prettify(s)
}

func (s LanceTableTask) GoString() string {
	return s.String()
}

func (s *LanceTableTask) GetBranch() *string {
	return s.Branch
}

func (s *LanceTableTask) GetCatalogId() *string {
	return s.CatalogId
}

func (s *LanceTableTask) GetCompactEnabled() *bool {
	return s.CompactEnabled
}

func (s *LanceTableTask) GetConfig() map[string]*string {
	return s.Config
}

func (s *LanceTableTask) GetConfigVersion() *int64 {
	return s.ConfigVersion
}

func (s *LanceTableTask) GetDeploymentId() *string {
	return s.DeploymentId
}

func (s *LanceTableTask) GetDue() *bool {
	return s.Due
}

func (s *LanceTableTask) GetIndexEnabled() *bool {
	return s.IndexEnabled
}

func (s *LanceTableTask) GetIntervalSeconds() *int32 {
	return s.IntervalSeconds
}

func (s *LanceTableTask) GetNamespaceName() *string {
	return s.NamespaceName
}

func (s *LanceTableTask) GetNextRunAt() *int64 {
	return s.NextRunAt
}

func (s *LanceTableTask) GetStatus() *string {
	return s.Status
}

func (s *LanceTableTask) GetTableName() *string {
	return s.TableName
}

func (s *LanceTableTask) GetTableUri() *string {
	return s.TableUri
}

func (s *LanceTableTask) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *LanceTableTask) SetBranch(v string) *LanceTableTask {
	s.Branch = &v
	return s
}

func (s *LanceTableTask) SetCatalogId(v string) *LanceTableTask {
	s.CatalogId = &v
	return s
}

func (s *LanceTableTask) SetCompactEnabled(v bool) *LanceTableTask {
	s.CompactEnabled = &v
	return s
}

func (s *LanceTableTask) SetConfig(v map[string]*string) *LanceTableTask {
	s.Config = v
	return s
}

func (s *LanceTableTask) SetConfigVersion(v int64) *LanceTableTask {
	s.ConfigVersion = &v
	return s
}

func (s *LanceTableTask) SetDeploymentId(v string) *LanceTableTask {
	s.DeploymentId = &v
	return s
}

func (s *LanceTableTask) SetDue(v bool) *LanceTableTask {
	s.Due = &v
	return s
}

func (s *LanceTableTask) SetIndexEnabled(v bool) *LanceTableTask {
	s.IndexEnabled = &v
	return s
}

func (s *LanceTableTask) SetIntervalSeconds(v int32) *LanceTableTask {
	s.IntervalSeconds = &v
	return s
}

func (s *LanceTableTask) SetNamespaceName(v string) *LanceTableTask {
	s.NamespaceName = &v
	return s
}

func (s *LanceTableTask) SetNextRunAt(v int64) *LanceTableTask {
	s.NextRunAt = &v
	return s
}

func (s *LanceTableTask) SetStatus(v string) *LanceTableTask {
	s.Status = &v
	return s
}

func (s *LanceTableTask) SetTableName(v string) *LanceTableTask {
	s.TableName = &v
	return s
}

func (s *LanceTableTask) SetTableUri(v string) *LanceTableTask {
	s.TableUri = &v
	return s
}

func (s *LanceTableTask) SetUpdatedAt(v int64) *LanceTableTask {
	s.UpdatedAt = &v
	return s
}

func (s *LanceTableTask) Validate() error {
	return dara.Validate(s)
}
