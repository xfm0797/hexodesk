package core

import (
	"errors"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// ConfigStore 读写 Hexo 的 _config.yml。
// 表单模式使用 yaml.Node 原地修改，尽量保留原有注释、顺序与缩进；
// 原始模式在写回前做 YAML 合法性校验，避免把站点改坏。
type ConfigStore struct {
	path string
}

func NewConfigStore(sitePath string) *ConfigStore {
	return &ConfigStore{path: filepath.Join(sitePath, "_config.yml")}
}

func (c *ConfigStore) Path() string { return c.path }

func (c *ConfigStore) Raw() (string, error) {
	return readTextFile(c.path)
}

func (c *ConfigStore) rootNode(raw string) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, fmtErr("YAML 格式错误: %v", err)
	}
	if len(doc.Content) == 0 {
		return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, errors.New("配置文件顶层必须是键值映射")
	}
	return root, nil
}

func (c *ConfigStore) Form() (ConfigForm, error) {
	raw, err := c.Raw()
	if err != nil {
		return ConfigForm{}, err
	}
	root, err := c.rootNode(raw)
	if err != nil {
		return ConfigForm{}, err
	}
	deploy := deployMapping(root, false)

	return ConfigForm{
		Title:        getScalar(root, "title"),
		Subtitle:     getScalar(root, "subtitle"),
		Description:  getScalar(root, "description"),
		Author:       getScalar(root, "author"),
		Language:     getScalar(root, "language"),
		URL:          getScalar(root, "url"),
		Root:         getScalar(root, "root"),
		Theme:        getScalar(root, "theme"),
		DeployType:   getScalar(deploy, "type"),
		DeployRepo:   getScalar(deploy, "repo"),
		DeployBranch: getScalar(deploy, "branch"),
	}, nil
}

// Update 只修改表单覆盖的字段，其余配置项原样保留。
func (c *ConfigStore) Update(form ConfigForm) error {
	raw, err := c.Raw()
	if err != nil {
		return err
	}
	doc := yaml.Node{}
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return fmtErr("原配置文件不是合法 YAML: %v", err)
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return errors.New("配置文件顶层必须是键值映射")
	}

	setScalar(root, "title", form.Title)
	setScalar(root, "subtitle", form.Subtitle)
	setScalar(root, "description", form.Description)
	setScalar(root, "author", form.Author)
	setScalar(root, "language", form.Language)
	setScalar(root, "url", form.URL)
	setScalar(root, "root", form.Root)
	setScalar(root, "theme", form.Theme)

	deploy := deployMapping(root, true)
	setScalar(deploy, "type", form.DeployType)
	setScalar(deploy, "repo", form.DeployRepo)
	setScalar(deploy, "branch", form.DeployBranch)

	out, err := yaml.Marshal(&doc)
	if err != nil {
		return fmtErr("生成配置失败: %v", err)
	}
	return writeTextFileAtomic(c.path, string(out))
}

// WriteRaw 校验合法性后写入原始 YAML。
func (c *ConfigStore) WriteRaw(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return errors.New("配置内容不能为空")
	}
	doc := yaml.Node{}
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return fmtErr("YAML 语法错误，已拒绝保存: %v", err)
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return errors.New("配置顶层必须是键值映射，已拒绝保存")
	}
	return writeTextFileAtomic(c.path, raw)
}

// ValidateDeploy 在部署前检查配置完整性，返回可读的中文问题列表。
func ValidateDeploy(form ConfigForm) []string {
	problems := []string{}
	t := strings.TrimSpace(form.DeployType)
	if t == "" {
		problems = append(problems, "未填写部署方式（deploy.type）")
		return problems
	}
	if strings.EqualFold(t, "git") {
		if strings.TrimSpace(form.DeployRepo) == "" {
			problems = append(problems, "使用 git 部署时必须填写仓库地址（deploy.repo）")
		}
		if strings.TrimSpace(form.DeployBranch) == "" {
			problems = append(problems, "建议填写部署分支（deploy.branch），例如 gh-pages")
		}
	}
	return problems
}

// --- yaml.Node helpers -----------------------------------------------------

func mapPair(m *yaml.Node, key string) (int, *yaml.Node) {
	if m == nil || m.Kind != yaml.MappingNode {
		return -1, nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return i, m.Content[i+1]
		}
	}
	return -1, nil
}

func getScalar(m *yaml.Node, key string) string {
	_, v := mapPair(m, key)
	if v == nil {
		return ""
	}
	return strings.TrimSpace(v.Value)
}

func setScalar(m *yaml.Node, key, value string) {
	if m == nil {
		return
	}
	_, v := mapPair(m, key)
	if v == nil {
		m.Content = append(m.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value},
		)
		return
	}
	v.Kind = yaml.ScalarNode
	v.Tag = "!!str"
	v.Value = value
	v.Style = 0
	v.Content = nil
	v.Alias = nil
}

// deployMapping 兼容 Hexo 默认的 deploy: 映射写法与部分主题的序列写法。
func deployMapping(root *yaml.Node, create bool) *yaml.Node {
	_, node := mapPair(root, "deploy")
	if node == nil {
		if !create {
			return nil
		}
		node = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		root.Content = append(root.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "deploy"}, node)
		return node
	}
	if node.Kind == yaml.MappingNode {
		return node
	}
	// deploy: 后没有内容时，yaml.v3 会解析成 null 标量。
	// 此时必须就地替换该节点，否则会追加第二个 deploy 键，产生重复键。
	if node.Kind == yaml.ScalarNode && node.Tag == "!!null" {
		if !create {
			return nil
		}
		m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		*node = *m
		return node
	}
	if node.Kind == yaml.SequenceNode {
		if len(node.Content) > 0 && node.Content[0].Kind == yaml.MappingNode {
			return node.Content[0]
		}
		if create {
			m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			node.Content = []*yaml.Node{m}
			return m
		}
	}
	return nil
}
