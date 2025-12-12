# 贡献指南

感谢您对邮件发送服务的关注！我们欢迎各种形式的贡献。

## 如何贡献

### 报告问题

如果您发现了 bug 或有功能建议，请：

1. 检查 [Issues](https://github.com/yourusername/mailservice/issues) 中是否已有相关问题
2. 如果没有，创建新的 Issue，包含：
   - 问题描述
   - 复现步骤
   - 预期行为
   - 实际行为
   - 环境信息（Go 版本、操作系统等）

### 提交代码

1. Fork 本仓库
2. 创建功能分支：`git checkout -b feature/your-feature`
3. 提交更改：`git commit -m 'Add some feature'`
4. 推送到分支：`git push origin feature/your-feature`
5. 提交 Pull Request

### 代码规范

- 遵循 Go 代码规范
- 添加必要的注释
- 确保代码通过 `go fmt` 和 `go vet`
- 添加单元测试（如果适用）

### 添加新功能

在添加新功能前，建议：

1. 先创建 Issue 讨论功能需求
2. 确保新功能符合项目目标
3. 更新相关文档
4. 添加测试用例

## 开发环境设置

```bash
# 克隆仓库
git clone https://github.com/yourusername/mailservice.git
cd mailservice

# 安装依赖
go mod download

# 运行测试
make test

# 运行服务
make run
```

## 提交信息规范

提交信息应该清晰描述更改内容：

- `feat: 添加新功能`
- `fix: 修复 bug`
- `docs: 更新文档`
- `style: 代码格式调整`
- `refactor: 代码重构`
- `test: 添加测试`
- `chore: 构建过程或辅助工具的变动`

## 许可证

贡献的代码将使用与项目相同的 MIT 许可证。

