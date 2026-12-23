// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSavedQuery interface {
	dara.Model
	String() string
	GoString() string
	SetCategoryId(v string) *SavedQuery
	GetCategoryId() *string
	SetCreatedAt(v int64) *SavedQuery
	GetCreatedAt() *int64
	SetCreatedBy(v string) *SavedQuery
	GetCreatedBy() *string
	SetDefaultCatalog(v string) *SavedQuery
	GetDefaultCatalog() *string
	SetDefaultDatabase(v string) *SavedQuery
	GetDefaultDatabase() *string
	SetId(v string) *SavedQuery
	GetId() *string
	SetName(v string) *SavedQuery
	GetName() *string
	SetResource(v *SavedQueryResource) *SavedQuery
	GetResource() *SavedQueryResource
	SetSql(v string) *SavedQuery
	GetSql() *string
	SetType(v string) *SavedQuery
	GetType() *string
	SetUpdatedAt(v int64) *SavedQuery
	GetUpdatedAt() *int64
	SetUpdatedBy(v string) *SavedQuery
	GetUpdatedBy() *string
	SetVersion(v int64) *SavedQuery
	GetVersion() *int64
}

type SavedQuery struct {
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
	// SQL 原文，可为空字符串、DDL、DML、多条或未完成 SQL；最多 65536 个 UTF-8 字节。保存时不解析、不执行、不去除空白。
	//
	// This parameter is required.
	Sql *string `json:"sql,omitempty" xml:"sql,omitempty"`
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

func (s SavedQuery) String() string {
	return dara.Prettify(s)
}

func (s SavedQuery) GoString() string {
	return s.String()
}

func (s *SavedQuery) GetCategoryId() *string {
	return s.CategoryId
}

func (s *SavedQuery) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *SavedQuery) GetCreatedBy() *string {
	return s.CreatedBy
}

func (s *SavedQuery) GetDefaultCatalog() *string {
	return s.DefaultCatalog
}

func (s *SavedQuery) GetDefaultDatabase() *string {
	return s.DefaultDatabase
}

func (s *SavedQuery) GetId() *string {
	return s.Id
}

func (s *SavedQuery) GetName() *string {
	return s.Name
}

func (s *SavedQuery) GetResource() *SavedQueryResource {
	return s.Resource
}

func (s *SavedQuery) GetSql() *string {
	return s.Sql
}

func (s *SavedQuery) GetType() *string {
	return s.Type
}

func (s *SavedQuery) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *SavedQuery) GetUpdatedBy() *string {
	return s.UpdatedBy
}

func (s *SavedQuery) GetVersion() *int64 {
	return s.Version
}

func (s *SavedQuery) SetCategoryId(v string) *SavedQuery {
	s.CategoryId = &v
	return s
}

func (s *SavedQuery) SetCreatedAt(v int64) *SavedQuery {
	s.CreatedAt = &v
	return s
}

func (s *SavedQuery) SetCreatedBy(v string) *SavedQuery {
	s.CreatedBy = &v
	return s
}

func (s *SavedQuery) SetDefaultCatalog(v string) *SavedQuery {
	s.DefaultCatalog = &v
	return s
}

func (s *SavedQuery) SetDefaultDatabase(v string) *SavedQuery {
	s.DefaultDatabase = &v
	return s
}

func (s *SavedQuery) SetId(v string) *SavedQuery {
	s.Id = &v
	return s
}

func (s *SavedQuery) SetName(v string) *SavedQuery {
	s.Name = &v
	return s
}

func (s *SavedQuery) SetResource(v *SavedQueryResource) *SavedQuery {
	s.Resource = v
	return s
}

func (s *SavedQuery) SetSql(v string) *SavedQuery {
	s.Sql = &v
	return s
}

func (s *SavedQuery) SetType(v string) *SavedQuery {
	s.Type = &v
	return s
}

func (s *SavedQuery) SetUpdatedAt(v int64) *SavedQuery {
	s.UpdatedAt = &v
	return s
}

func (s *SavedQuery) SetUpdatedBy(v string) *SavedQuery {
	s.UpdatedBy = &v
	return s
}

func (s *SavedQuery) SetVersion(v int64) *SavedQuery {
	s.Version = &v
	return s
}

func (s *SavedQuery) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}
