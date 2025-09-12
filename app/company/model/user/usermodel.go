// usermodel.go
package user

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

var _ UserModel = (*customUserModel)(nil)

type (
	// UserModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserModel.
	UserModel interface {
		userModel
		withSession(session sqlx.Session) UserModel

		FindByPage(ctx context.Context, req PageRequest) (*PageResponse, error)                                  // 分页查询
		CreateUserWithProfileTx(ctx context.Context, user *User, profile *UserProfile) (userID int64, err error) // 多表事务
		FindUserWithProfile(ctx context.Context, userID int64) (*UserWithProfile, error)                         // 连表查询
		insertProfile(ctx context.Context, profile *UserProfile) (sql.Result, error)                             // 内部：插入个人资料
		FindAll(ctx context.Context, orderBy string) ([]*User, error)                                            // 查询所有用户

		// 导入导出方法
		ExportToCSV(ctx context.Context, filename string) error                          // 导出为CSV
		ExportToJSON(ctx context.Context, filename string) error                         // 导出为JSON
		ImportFromCSV(ctx context.Context, filename string, batchSize int) (int, error)  // 从CSV导入
		ImportFromJSON(ctx context.Context, filename string, batchSize int) (int, error) // 从JSON导入
		BatchInsert(ctx context.Context, users []*User, batchSize int) (int, error)

		// 文件上传相关方法
		SaveUploadedFile(ctx context.Context, file *multipart.FileHeader, userID int64, fileType string) (*UploadedFile, error) // 保存上传的文件
		GetUserFiles(ctx context.Context, userID int64, fileType string) ([]*UploadedFile, error)                               // 获取用户上传的文件列表
		GetFileByID(ctx context.Context, fileID int64) (*UploadedFile, error)                                                   // 根据ID获取文件信息
		DeleteFile(ctx context.Context, fileID int64) error                                                                     // 删除文件
	}

	customUserModel struct {
		*defaultUserModel // 继承基础模型的CRUD方法
	}
)

// --------------------------- 补充分页相关结构体 ---------------------------
// PageRequest 分页查询请求参数（支持关键词搜索）
type PageRequest struct {
	Page    int    `json:"page"`    // 当前页码（从1开始）
	Size    int    `json:"size"`    // 每页条数（默认10，最大100）
	Keyword string `json:"keyword"` // 搜索关键词（匹配用户名）
}

// PageResponse 分页查询响应结果
type PageResponse struct {
	List  []*User `json:"list"`  // 当前页数据列表
	Total int64   `json:"total"` // 总记录数
	Page  int     `json:"page"`  // 当前页码
	Size  int     `json:"size"`  // 每页条数
}

// --------------------------- 补充连表查询相关结构体 ---------------------------
// UserProfile 用户个人资料结构体（假设关联表：user_profile）
// 表结构建议：id(int64, 主键)、user_id(int64, 外键关联user.id)、avatar(varchar)、phone(varchar)
type UserProfile struct {
	Id     int64          `db:"id"`      // 资料ID
	UserId int64          `db:"user_id"` // 关联用户ID
	Avatar sql.NullString `db:"avatar"`  // 头像URL
	Phone  sql.NullString `db:"phone"`   // 手机号
}

// UserWithProfile 用户+个人资料关联结构体（连表查询返回结果）
type UserWithProfile struct {
	Id         int64          `db:"id"`         // 用户ID（来自user表）
	Username   sql.NullString `db:"username"`   // 用户名（来自user表）
	Password   sql.NullString `db:"password"`   // 密码（来自user表）
	ProfileId  int64          `db:"profile_id"` // 资料ID（来自user_profile表，别名避免冲突）
	ProfileUrl sql.NullString `db:"avatar"`     // 头像（来自user_profile表）
	Phone      sql.NullString `db:"phone"`      // 手机号（来自user_profile表）
}

// UploadedFile 上传文件信息结构体
type UploadedFile struct {
	ID           int64     `db:"id"`            // 文件ID
	UserID       int64     `db:"user_id"`       // 用户ID
	FileName     string    `db:"file_name"`     // 文件名
	OriginalName string    `db:"original_name"` // 原始文件名
	FileSize     int64     `db:"file_size"`     // 文件大小
	FileType     string    `db:"file_type"`     // 文件类型（avatar, document, image等）
	FilePath     string    `db:"file_path"`     // 文件存储路径
	MimeType     string    `db:"mime_type"`     // MIME类型
	UploadTime   time.Time `db:"upload_time"`   // 上传时间
	Status       int       `db:"status"`        // 文件状态（1:正常, 0:已删除）
}

// 文件上传配置
const (
	UploadDir       = "./uploads"                                                                                                  // 文件上传目录
	MaxUploadSize   = 10 << 20                                                                                                     // 最大上传大小10MB
	AllowedAvatar   = "image/jpeg,image/png,image/gif"                                                                             // 允许的头像类型
	AllowedDocument = "application/pdf,application/msword,application/vnd.openxmlformats-officedocument.wordprocessingml.document" // 允许的文档类型
)

// NewUserModel returns a model for the database table.
func NewUserModel(conn sqlx.SqlConn) UserModel {
	return &customUserModel{
		defaultUserModel: newUserModel(conn),
	}
}

func (m *customUserModel) withSession(session sqlx.Session) UserModel {
	return NewUserModel(sqlx.NewSqlConnFromSession(session))
}

// FindByPage 分页查询用户列表（支持用户名关键词搜索）
func (m *customUserModel) FindByPage(ctx context.Context, req PageRequest) (*PageResponse, error) {
	// 1. 处理分页边界（避免非法参数）
	page := req.Page
	if page < 1 {
		page = 1
	}
	size := req.Size
	if size < 1 || size > 100 { // 限制最大条数，防止数据库压力
		size = 10
	}
	offset := (page - 1) * size

	// 2. 构建查询条件（关键词搜索：模糊匹配用户名）
	where := "1=1"
	args := make([]interface{}, 0)
	if req.Keyword != "" {
		where += " AND `username` LIKE CONCAT('%', ?, '%')"
		args = append(args, req.Keyword)
	}

	// 3. 统计总记录数（用于计算总页数）
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s", m.table, where)
	var total int64
	err := m.conn.QueryRowCtx(ctx, &total, countSQL, args...)
	if err != nil {
		return nil, fmt.Errorf("统计用户总数失败: %w", err)
	}

	// 4. 查询当前页数据
	dataSQL := fmt.Sprintf(
		"SELECT %s FROM %s WHERE %s ORDER BY `id` DESC LIMIT ? OFFSET ?",
		userRows, // 继承生成的字段列表（避免硬编码）
		m.table,
		where,
	)
	// 补充分页参数（limit + offset）
	args = append(args, size, offset)

	// 5. 执行查询并映射结果
	var list []*User
	err = m.conn.QueryRowsCtx(ctx, &list, dataSQL, args...)
	if err != nil {
		return nil, fmt.Errorf("查询用户列表失败: %w", err)
	}

	// 6. 构造响应
	return &PageResponse{
		List:  list,
		Total: total,
		Page:  page,
		Size:  size,
	}, nil
}

// insertProfile 内部方法：插入用户个人资料（仅事务内调用）
func (m *customUserModel) insertProfile(ctx context.Context, profile *UserProfile) (sql.Result, error) {
	// 插入SQL（排除自增ID，假设user_profile.id为自增）
	query := `INSERT INTO user_profile (user_id, avatar, phone) VALUES (?, ?, ?)`
	return m.conn.ExecCtx(
		ctx,
		query,
		profile.UserId,
		profile.Avatar,
		profile.Phone,
	)
}

// CreateUserWithProfileTx 事务：同时创建用户和关联个人资料
func (m *customUserModel) CreateUserWithProfileTx(ctx context.Context, user *User, profile *UserProfile) (userID int64, err error) {
	// 使用 go-zero 的 Transact 方法处理事务
	err = m.conn.Transact(func(session sqlx.Session) error {
		// 绑定事务会话到模型
		txModel := m.withSession(session)

		// 插入用户
		userResult, err := txModel.Insert(ctx, user)
		if err != nil {
			return fmt.Errorf("插入用户失败: %w", err)
		}

		// 获取用户自增ID
		userID, err = userResult.LastInsertId()
		if err != nil {
			return fmt.Errorf("获取用户ID失败: %w", err)
		}

		// 绑定用户ID到个人资料
		profile.UserId = userID

		// 插入个人资料
		if _, err := txModel.insertProfile(ctx, profile); err != nil {
			return fmt.Errorf("插入个人资料失败: %w", err)
		}

		return nil
	})

	if err != nil {
		return 0, fmt.Errorf("事务执行失败: %w", err)
	}

	return userID, nil
}

// FindUserWithProfile 连表查询：根据用户ID获取用户+关联个人资料
func (m *customUserModel) FindUserWithProfile(ctx context.Context, userID int64) (*UserWithProfile, error) {
	// 连表SQL：LEFT JOIN 确保无资料时仍返回用户信息
	// 注意字段别名（profile.id → profile_id）避免与user.id冲突
	query := `
		SELECT 
			u.id, u.username, u.password,
			up.id AS profile_id, up.avatar, up.phone
		FROM 
			` + m.table + ` u
		LEFT JOIN 
			user_profile up ON u.id = up.user_id
		WHERE 
			u.id = ?
		LIMIT 1
	`

	var resp UserWithProfile
	// 执行查询并映射结果
	err := m.conn.QueryRowCtx(ctx, &resp, query, userID)
	switch {
	case err == nil:
		return &resp, nil
	case err == sqlx.ErrNotFound:
		return nil, ErrNotFound // 复用原有"未找到"错误定义
	default:
		return nil, fmt.Errorf("连表查询用户资料失败: %w", err)
	}
}

// FindAll 查询所有用户数据（带排序）
func (m *customUserModel) FindAll(ctx context.Context, orderBy string) ([]*User, error) {
	if orderBy == "" {
		orderBy = "id DESC" // 默认按ID降序
	}

	query := fmt.Sprintf("SELECT %s FROM %s ORDER BY %s", userRows, m.table, orderBy)

	var users []*User
	err := m.conn.QueryRowsCtx(ctx, &users, query)
	if err != nil {
		return nil, fmt.Errorf("查询所有用户失败: %w", err)
	}

	return users, nil
}

// ExportToCSV 导出用户数据到CSV文件
func (m *customUserModel) ExportToCSV(ctx context.Context, filename string) error {
	// 查询所有用户数据
	users, err := m.FindAll(ctx, "id")
	if err != nil {
		return fmt.Errorf("查询用户数据失败: %w", err)
	}

	// 创建或打开CSV文件
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建CSV文件失败: %w", err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {

		}
	}(file)

	// 创建CSV写入器
	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入CSV表头
	header := []string{"ID", "用户名", "密码", "创建时间"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("写入CSV表头失败: %w", err)
	}

	// 写入用户数据
	for _, user := range users {
		record := []string{
			strconv.FormatInt(user.Id, 10),
			user.Username.String,
			user.Password.String,
			// 如果有创建时间字段，可以添加
			// user.CreatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("写入CSV记录失败: %w", err)
		}
	}

	return nil
}

// ExportToJSON 导出用户数据到JSON文件
func (m *customUserModel) ExportToJSON(ctx context.Context, filename string) error {
	// 查询所有用户数据
	users, err := m.FindAll(ctx, "id")
	if err != nil {
		return fmt.Errorf("查询用户数据失败: %w", err)
	}

	// 创建或打开JSON文件
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建JSON文件失败: %w", err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {

		}
	}(file)

	// 创建JSON编码器
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ") // 设置缩进，便于阅读

	// 编码用户数据到JSON文件
	if err := encoder.Encode(users); err != nil {
		return fmt.Errorf("编码JSON数据失败: %w", err)
	}

	return nil
}

// ImportFromCSV 从CSV文件导入用户数据
func (m *customUserModel) ImportFromCSV(ctx context.Context, filename string, batchSize int) (int, error) {
	// 打开CSV文件
	file, err := os.Open(filename)
	if err != nil {
		return 0, fmt.Errorf("打开CSV文件失败: %w", err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {

		}
	}(file)

	// 创建CSV读取器
	reader := csv.NewReader(file)

	// 跳过表头（如果有）
	if _, err := reader.Read(); err != nil && err != io.EOF {
		return 0, fmt.Errorf("读取CSV表头失败: %w", err)
	}

	var users []*User
	count := 0

	// 读取CSV记录
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return count, fmt.Errorf("读取CSV记录失败: %w", err)
		}

		// 解析CSV记录为用户对象
		if len(record) < 3 {
			continue // 跳过不完整的记录
		}

		id, _ := strconv.ParseInt(record[0], 10, 64)
		user := &User{
			Id:       id,
			Username: sql.NullString{String: record[1], Valid: record[1] != ""},
			Password: sql.NullString{String: record[2], Valid: record[2] != ""},
		}

		users = append(users, user)

		// 批量插入
		if len(users) >= batchSize {
			inserted, err := m.BatchInsert(ctx, users, batchSize)
			count += inserted
			if err != nil {
				return count, err
			}
			users = users[:0] // 清空切片
		}
	}

	// 插入剩余的用户
	if len(users) > 0 {
		inserted, err := m.BatchInsert(ctx, users, batchSize)
		count += inserted
		if err != nil {
			return count, err
		}
	}

	return count, nil
}

// ImportFromJSON 从JSON文件导入用户数据
func (m *customUserModel) ImportFromJSON(ctx context.Context, filename string, batchSize int) (int, error) {
	// 打开JSON文件
	file, err := os.Open(filename)
	if err != nil {
		return 0, fmt.Errorf("打开JSON文件失败: %w", err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {

		}
	}(file)

	// 创建JSON解码器
	decoder := json.NewDecoder(file)

	// 读取开头的数组标记
	if _, err := decoder.Token(); err != nil {
		return 0, fmt.Errorf("解析JSON起始标记失败: %w", err)
	}

	var users []*User
	count := 0

	// 解码JSON数据
	for decoder.More() {
		var user User
		if err := decoder.Decode(&user); err != nil {
			return count, fmt.Errorf("解码JSON记录失败: %w", err)
		}

		users = append(users, &user)

		// 批量插入
		if len(users) >= batchSize {
			inserted, err := m.BatchInsert(ctx, users, batchSize)
			count += inserted
			if err != nil {
				return count, err
			}
			users = users[:0] // 清空切片
		}
	}

	// 插入剩余的用户
	if len(users) > 0 {
		inserted, err := m.BatchInsert(ctx, users, batchSize)
		count += inserted
		if err != nil {
			return count, err
		}
	}

	// 读取结尾的数组标记
	if _, err := decoder.Token(); err != nil {
		return count, fmt.Errorf("解析JSON结束标记失败: %w", err)
	}

	return count, nil
}

// BatchInsert 批量插入用户数据
func (m *customUserModel) BatchInsert(ctx context.Context, users []*User, batchSize int) (int, error) {
	if len(users) == 0 {
		return 0, nil
	}
	// 使用 go-zero 的 Transact 方法处理事务
	count := 0
	err := m.conn.Transact(func(session sqlx.Session) error {
		// 绑定事务会话到模型
		txModel := m.withSession(session)
		// 批量插入用户
		for _, user := range users {
			_, err := txModel.Insert(ctx, user)
			if err != nil {
				return fmt.Errorf("插入用户失败: %w", err)
			}
			count++
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("事务执行失败: %w", err)
	}
	return count, nil
}

// SaveUploadedFile 保存上传的文件
func (m *customUserModel) SaveUploadedFile(ctx context.Context, file *multipart.FileHeader, userID int64, fileType string) (*UploadedFile, error) {
	// 验证文件大小
	if file.Size > MaxUploadSize {
		return nil, fmt.Errorf("文件大小超过限制(%d字节)", MaxUploadSize)
	}

	// 打开上传的文件
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer func(src multipart.File) {
		err := src.Close()
		if err != nil {

		}
	}(src)

	// 创建上传目录（如果不存在）
	if err := os.MkdirAll(UploadDir, 0755); err != nil {
		return nil, fmt.Errorf("创建上传目录失败: %w", err)
	}

	// 生成唯一文件名
	ext := filepath.Ext(file.Filename)
	uniqueName := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), GenerateRandomString(8), ext)
	filePath := filepath.Join(UploadDir, uniqueName)

	// 创建目标文件
	dst, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer func(dst *os.File) {
		err := dst.Close()
		if err != nil {

		}
	}(dst)

	// 复制文件内容
	if _, err = io.Copy(dst, src); err != nil {
		return nil, fmt.Errorf("保存文件内容失败: %w", err)
	}

	// 保存文件信息到数据库
	uploadedFile := &UploadedFile{
		UserID:       userID,
		FileName:     uniqueName,
		OriginalName: file.Filename,
		FileSize:     file.Size,
		FileType:     fileType,
		FilePath:     filePath,
		MimeType:     file.Header.Get("Content-Type"),
		UploadTime:   time.Now(),
		Status:       1,
	}

	// 使用事务保存文件信息
	err = m.conn.Transact(func(session sqlx.Session) error {
		query := `INSERT INTO uploaded_files 
                 (user_id, file_name, original_name, file_size, file_type, file_path, mime_type, upload_time, status) 
                 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

		result, err := session.ExecCtx(ctx, query,
			uploadedFile.UserID,
			uploadedFile.FileName,
			uploadedFile.OriginalName,
			uploadedFile.FileSize,
			uploadedFile.FileType,
			uploadedFile.FilePath,
			uploadedFile.MimeType,
			uploadedFile.UploadTime,
			uploadedFile.Status,
		)

		if err != nil {
			return fmt.Errorf("保存文件信息到数据库失败: %w", err)
		}

		// 获取插入的ID
		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("获取文件ID失败: %w", err)
		}

		uploadedFile.ID = id
		return nil
	})

	if err != nil {
		// 如果数据库保存失败，删除已上传的文件
		err := os.Remove(filePath)
		if err != nil {
			return nil, err
		}
		return nil, err
	}

	return uploadedFile, nil
}

// GetUserFiles 获取用户上传的文件列表
func (m *customUserModel) GetUserFiles(ctx context.Context, userID int64, fileType string) ([]*UploadedFile, error) {
	var files []*UploadedFile
	var query string
	var args []interface{}

	if fileType == "" {
		query = "SELECT * FROM uploaded_files WHERE user_id = ? AND status = 1 ORDER BY upload_time DESC"
		args = []interface{}{userID}
	} else {
		query = "SELECT * FROM uploaded_files WHERE user_id = ? AND file_type = ? AND status = 1 ORDER BY upload_time DESC"
		args = []interface{}{userID, fileType}
	}

	err := m.conn.QueryRowsCtx(ctx, &files, query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询用户文件列表失败: %w", err)
	}

	return files, nil
}

// GetFileByID 根据ID获取文件信息
func (m *customUserModel) GetFileByID(ctx context.Context, fileID int64) (*UploadedFile, error) {
	query := "SELECT * FROM uploaded_files WHERE id = ? AND status = 1"

	var file UploadedFile
	err := m.conn.QueryRowCtx(ctx, &file, query, fileID)
	if err != nil {
		if err == sqlx.ErrNotFound {
			return nil, fmt.Errorf("文件不存在")
		}
		return nil, fmt.Errorf("查询文件信息失败: %w", err)
	}

	return &file, nil
}

// DeleteFile 删除文件（标记为已删除状态）
func (m *customUserModel) DeleteFile(ctx context.Context, fileID int64) error {
	// 先获取文件信息
	file, err := m.GetFileByID(ctx, fileID)
	if err != nil {
		return err
	}

	// 使用事务删除文件
	err = m.conn.Transact(func(session sqlx.Session) error {
		// 标记文件为已删除状态
		query := "UPDATE uploaded_files SET status = 0 WHERE id = ?"
		_, err := session.ExecCtx(ctx, query, fileID)
		if err != nil {
			return fmt.Errorf("更新文件状态失败: %w", err)
		}

		// 删除实际文件
		if err := os.Remove(file.FilePath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("删除实际文件失败: %w", err)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("删除文件事务失败: %w", err)
	}

	return nil
}

// GenerateRandomString 生成随机字符串（用于生成唯一文件名）
func GenerateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}
