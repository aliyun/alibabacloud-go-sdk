// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateSqlFromNLRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDbId(v string) *GenerateSqlFromNLRequest
	GetDbId() *string
	SetDialect(v string) *GenerateSqlFromNLRequest
	GetDialect() *string
	SetKnowledge(v string) *GenerateSqlFromNLRequest
	GetKnowledge() *string
	SetLevel(v string) *GenerateSqlFromNLRequest
	GetLevel() *string
	SetModel(v string) *GenerateSqlFromNLRequest
	GetModel() *string
	SetQuestion(v string) *GenerateSqlFromNLRequest
	GetQuestion() *string
	SetRealLoginUserUid(v string) *GenerateSqlFromNLRequest
	GetRealLoginUserUid() *string
	SetTableNames(v string) *GenerateSqlFromNLRequest
	GetTableNames() *string
}

type GenerateSqlFromNLRequest struct {
	// The database ID. You can call the [ListDatabases](https://help.aliyun.com/document_detail/141873.html) operation to obtain this ID.
	//
	// The API operation uses the schema from this database to generate the SQL statement.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1***
	DbId *string `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The SQL dialect. If unspecified, the system defaults to `MySQL` and generates a standard SQL statement.
	//
	// example:
	//
	// MySQL
	Dialect *string `json:"Dialect,omitempty" xml:"Dialect,omitempty"`
	// Supplementary business information to help the model better understand the question.
	//
	// example:
	//
	// state>0 indicates success
	Knowledge *string `json:"Knowledge,omitempty" xml:"Knowledge,omitempty"`
	// The processing level. The default value is `base`.
	//
	// example:
	//
	// base
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// The Qwen series model to use.
	//
	// example:
	//
	// qwen-plus
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The natural language question to convert into an SQL statement.
	//
	// This parameter is required.
	//
	// example:
	//
	// Query the number of user visits today
	Question *string `json:"Question,omitempty" xml:"Question,omitempty"`
	// The Alibaba Cloud account ID of the user who calls the operation.
	//
	// example:
	//
	// 21400447956867****
	RealLoginUserUid *string `json:"RealLoginUserUid,omitempty" xml:"RealLoginUserUid,omitempty"`
	// A comma-separated list of table names. If specified, the model uses only these tables to generate the SQL statement.
	//
	// example:
	//
	// users,orders
	TableNames *string `json:"TableNames,omitempty" xml:"TableNames,omitempty"`
}

func (s GenerateSqlFromNLRequest) String() string {
	return dara.Prettify(s)
}

func (s GenerateSqlFromNLRequest) GoString() string {
	return s.String()
}

func (s *GenerateSqlFromNLRequest) GetDbId() *string {
	return s.DbId
}

func (s *GenerateSqlFromNLRequest) GetDialect() *string {
	return s.Dialect
}

func (s *GenerateSqlFromNLRequest) GetKnowledge() *string {
	return s.Knowledge
}

func (s *GenerateSqlFromNLRequest) GetLevel() *string {
	return s.Level
}

func (s *GenerateSqlFromNLRequest) GetModel() *string {
	return s.Model
}

func (s *GenerateSqlFromNLRequest) GetQuestion() *string {
	return s.Question
}

func (s *GenerateSqlFromNLRequest) GetRealLoginUserUid() *string {
	return s.RealLoginUserUid
}

func (s *GenerateSqlFromNLRequest) GetTableNames() *string {
	return s.TableNames
}

func (s *GenerateSqlFromNLRequest) SetDbId(v string) *GenerateSqlFromNLRequest {
	s.DbId = &v
	return s
}

func (s *GenerateSqlFromNLRequest) SetDialect(v string) *GenerateSqlFromNLRequest {
	s.Dialect = &v
	return s
}

func (s *GenerateSqlFromNLRequest) SetKnowledge(v string) *GenerateSqlFromNLRequest {
	s.Knowledge = &v
	return s
}

func (s *GenerateSqlFromNLRequest) SetLevel(v string) *GenerateSqlFromNLRequest {
	s.Level = &v
	return s
}

func (s *GenerateSqlFromNLRequest) SetModel(v string) *GenerateSqlFromNLRequest {
	s.Model = &v
	return s
}

func (s *GenerateSqlFromNLRequest) SetQuestion(v string) *GenerateSqlFromNLRequest {
	s.Question = &v
	return s
}

func (s *GenerateSqlFromNLRequest) SetRealLoginUserUid(v string) *GenerateSqlFromNLRequest {
	s.RealLoginUserUid = &v
	return s
}

func (s *GenerateSqlFromNLRequest) SetTableNames(v string) *GenerateSqlFromNLRequest {
	s.TableNames = &v
	return s
}

func (s *GenerateSqlFromNLRequest) Validate() error {
	return dara.Validate(s)
}
