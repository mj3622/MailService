package template

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sync"
)

type Manager struct {
	templates map[string]*template.Template
	mu        sync.RWMutex
	templateDir string
}

func NewManager(templateDir string) (*Manager, error) {
	mgr := &Manager{
		templates:   make(map[string]*template.Template),
		templateDir: templateDir,
	}

	// 加载所有模板
	if err := mgr.LoadTemplates(); err != nil {
		return nil, err
	}

	return mgr, nil
}

func (m *Manager) LoadTemplates() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 读取模板目录
	entries, err := os.ReadDir(m.templateDir)
	if err != nil {
		return fmt.Errorf("读取模板目录失败: %w", err)
	}
	
	templateCount := 0

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if filepath.Ext(name) != ".html" {
			continue
		}

		templateName := name[:len(name)-5] // 移除 .html 后缀

		// 读取HTML模板
		htmlPath := filepath.Join(m.templateDir, name)
		htmlContent, err := os.ReadFile(htmlPath)
		if err != nil {
			return fmt.Errorf("读取模板文件 %s 失败: %w", htmlPath, err)
		}

		// 尝试读取对应的文本模板
		textPath := filepath.Join(m.templateDir, templateName+".txt")
		textContent, err := os.ReadFile(textPath)
		if err != nil {
			// 文本模板是可选的，如果不存在就使用HTML的纯文本版本
			textContent = []byte("")
		}

		// 解析HTML模板
		htmlTmpl, err := template.New(templateName + "_html").Parse(string(htmlContent))
		if err != nil {
			return fmt.Errorf("解析HTML模板 %s 失败: %w", templateName, err)
		}

		// 解析文本模板（如果存在）
		var textTmpl *template.Template
		if len(textContent) > 0 {
			textTmpl, err = template.New(templateName + "_text").Parse(string(textContent))
			if err != nil {
				return fmt.Errorf("解析文本模板 %s 失败: %w", templateName, err)
			}
		}

		m.templates[templateName] = htmlTmpl
		if textTmpl != nil {
			// 将文本模板存储为另一个键
			m.templates[templateName+"_text"] = textTmpl
		}
		templateCount++
	}

	if templateCount == 0 {
		return fmt.Errorf("未找到任何模板文件（.html）在目录: %s", m.templateDir)
	}

	return nil
}

func (m *Manager) Render(templateName string, data map[string]interface{}) (htmlContent string, textContent string, err error) {
	m.mu.RLock()
	htmlTmpl, exists := m.templates[templateName]
	m.mu.RUnlock()

	if !exists {
		return "", "", fmt.Errorf("模板 %s 不存在", templateName)
	}

	// 渲染HTML内容
	var htmlBuf bytes.Buffer
	if err := htmlTmpl.Execute(&htmlBuf, data); err != nil {
		return "", "", fmt.Errorf("渲染HTML模板失败: %w", err)
	}
	htmlContent = htmlBuf.String()

	// 渲染文本内容
	textTmpl, exists := m.templates[templateName+"_text"]
	if exists {
		var textBuf bytes.Buffer
		if err := textTmpl.Execute(&textBuf, data); err != nil {
			return "", "", fmt.Errorf("渲染文本模板失败: %w", err)
		}
		textContent = textBuf.String()
	} else {
		// 如果没有文本模板，使用HTML的简化版本
		textContent = htmlContent
	}

	return htmlContent, textContent, nil
}

func (m *Manager) Reload() error {
	return m.LoadTemplates()
}
