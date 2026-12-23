// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSavedQuerySummary interface {
	dara.Model
	String() string
	GoString() string
	SetCategoryId(v string) *SavedQuerySummary
	GetCategoryId() *string
	SetCreatedAt(v int64) *SavedQuerySummary
	GetCreatedAt() *int64
	SetCreatedBy(v string) *SavedQuerySummary
	GetCreatedBy() *string
	SetDefaultCatalog(v string) *SavedQuerySummary
	GetDefaultCatalog() *string
	SetDefaultDatabase(v string) *SavedQuerySummary
	GetDefaultDatabase() *string
	SetId(v string) *SavedQuerySummary
	GetId() *string
	SetName(v string) *SavedQuerySummary
	GetName() *string
	SetResource(v *SavedQueryResource) *SavedQuerySummary
	GetResource() *SavedQueryResource
	SetType(v string) *SavedQuerySummary
	GetType() *string
	SetUpdatedAt(v int64) *SavedQuerySummary
	GetUpdatedAt() *int64
	SetUpdatedBy(v string) *SavedQuerySummary
	GetUpdatedBy() *string
	SetVersion(v int64) *SavedQuerySummary
	GetVersion() *int64
}

type SavedQuerySummary struct {
	// 归属文件夹 ID，首期仅支持空字符串，表示根目录。
	//
	// This parameter is required.
	CategoryId *string `json:"categoryId,omitempty" xml:"categoryId,omitempty"`
	// 创建时间，Unix epoch 毫秒，由服务端生成，创建后不变。
	//
	// This parameter is required.
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// 创建者阿里云 UID，由服务端从认证身份取得，创建后不变。
	//
	// This parameter is required.
	CreatedBy *string `json:"createdBy,omitempty" xml:"createdBy,omitempty"`
	// 默认 Catalog 名称，沿用 SubmitQuery；非 null 时为 1–128 个 Unicode 字符，不能全为空白，原样保存。更新时改变 Catalog 须同时提交 defaultDatabase 或 null。
	//
	// This parameter is required.
	//
	// if can be null:
	// true
	DefaultCatalog *string `json:"defaultCatalog,omitempty" xml:"defaultCatalog,omitempty"`
	// 默认 Database 名称；非 null 时为 1–128 个 Unicode 字符，不能全为空白。defaultCatalog 为 null 时必须为 null。
	//
	// This parameter is required.
	//
	// if can be null:
	// true
	DefaultDatabase *string `json:"defaultDatabase,omitempty" xml:"defaultDatabase,omitempty"`
	// 脚本 ID，格式为 sq_ 加 32 位小写十六进制 UUID。
	//
	// This parameter is required.
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 脚本名称；去除两端空白后为 1–128 个 Unicode 字符，不能含控制字符，允许重名。
	//
	// This parameter is required.
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// DLF 查询资源；提交时必须同时提供 provider、spec。
	//
	// This parameter is required.
	Resource *SavedQueryResource `json:"resource,omitempty" xml:"resource,omitempty"`
	// 脚本类型，固定为 SQL。
	//
	// This parameter is required.
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// 最后修改时间，Unix epoch 毫秒，由服务端生成。
	//
	// This parameter is required.
	UpdatedAt *int64 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// 最后修改者阿里云 UID，由服务端从认证身份取得。
	//
	// This parameter is required.
	UpdatedBy *string `json:"updatedBy,omitempty" xml:"updatedBy,omitempty"`
	// 脚本版本；创建为 1，每次成功更新递增。更新请求携带最近读取或上次更新返回的版本。
	//
	// This parameter is required.
	Version *int64 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s SavedQuerySummary) String() string {
	return dara.Prettify(s)
}

func (s SavedQuerySummary) GoString() string {
	return s.String()
}

func (s *SavedQuerySummary) GetCategoryId() *string {
	return s.CategoryId
}

func (s *SavedQuerySummary) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *SavedQuerySummary) GetCreatedBy() *string {
	return s.CreatedBy
}

func (s *SavedQuerySummary) GetDefaultCatalog() *string {
	return s.DefaultCatalog
}

func (s *SavedQuerySummary) GetDefaultDatabase() *string {
	return s.DefaultDatabase
}

func (s *SavedQuerySummary) GetId() *string {
	return s.Id
}

func (s *SavedQuerySummary) GetName() *string {
	return s.Name
}

func (s *SavedQuerySummary) GetResource() *SavedQueryResource {
	return s.Resource
}

func (s *SavedQuerySummary) GetType() *string {
	return s.Type
}

func (s *SavedQuerySummary) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *SavedQuerySummary) GetUpdatedBy() *string {
	return s.UpdatedBy
}

func (s *SavedQuerySummary) GetVersion() *int64 {
	return s.Version
}

func (s *SavedQuerySummary) SetCategoryId(v string) *SavedQuerySummary {
	s.CategoryId = &v
	return s
}

func (s *SavedQuerySummary) SetCreatedAt(v int64) *SavedQuerySummary {
	s.CreatedAt = &v
	return s
}

func (s *SavedQuerySummary) SetCreatedBy(v string) *SavedQuerySummary {
	s.CreatedBy = &v
	return s
}

func (s *SavedQuerySummary) SetDefaultCatalog(v string) *SavedQuerySummary {
	s.DefaultCatalog = &v
	return s
}

func (s *SavedQuerySummary) SetDefaultDatabase(v string) *SavedQuerySummary {
	s.DefaultDatabase = &v
	return s
}

func (s *SavedQuerySummary) SetId(v string) *SavedQuerySummary {
	s.Id = &v
	return s
}

func (s *SavedQuerySummary) SetName(v string) *SavedQuerySummary {
	s.Name = &v
	return s
}

func (s *SavedQuerySummary) SetResource(v *SavedQueryResource) *SavedQuerySummary {
	s.Resource = v
	return s
}

func (s *SavedQuerySummary) SetType(v string) *SavedQuerySummary {
	s.Type = &v
	return s
}

func (s *SavedQuerySummary) SetUpdatedAt(v int64) *SavedQuerySummary {
	s.UpdatedAt = &v
	return s
}

func (s *SavedQuerySummary) SetUpdatedBy(v string) *SavedQuerySummary {
	s.UpdatedBy = &v
	return s
}

func (s *SavedQuerySummary) SetVersion(v int64) *SavedQuerySummary {
	s.Version = &v
	return s
}

func (s *SavedQuerySummary) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}
