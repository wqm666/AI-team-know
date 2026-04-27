import { useEffect, useState, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Card, Tabs, Button, message, Spin, Typography, Space, Tag, Tooltip,
  Input, List, Empty, Modal, Form, Select, Popconfirm,
} from 'antd';
import {
  ArrowLeftOutlined, SaveOutlined, EditOutlined,
  PlusOutlined, DeleteOutlined, DownOutlined, UpOutlined,
} from '@ant-design/icons';
import Markdown from 'react-markdown';
import { getRepo, updateRepoLayers, deleteKnowledgeItem, updateRepoDomain, listDomains } from '../api/client';
import type { Repo, KnowledgeItem, Pattern, Spec, Layers } from '../types';
import { MAX_CONTENT_LENGTH } from '../constants';

const { TextArea } = Input;
const { Text } = Typography;

export default function RepoDetail() {
  const { repoId } = useParams<{ repoId: string }>();
  const navigate = useNavigate();
  const [repo, setRepo] = useState<Repo | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [activeTab, setActiveTab] = useState('rules');
  const [domainEditing, setDomainEditing] = useState(false);
  const [domainValue, setDomainValue] = useState('');
  const [domainOptions, setDomainOptions] = useState<string[]>([]);

  const repoURL = decodeURIComponent(repoId || '');

  const fetchRepo = useCallback(async () => {
    setLoading(true);
    try {
      const data = await getRepo(repoURL);
      setRepo(data);
    } catch (e) {
      console.error('fetchRepo failed:', e);
      message.error('加载仓库失败');
    } finally {
      setLoading(false);
    }
  }, [repoURL]);

  useEffect(() => { fetchRepo(); }, [fetchRepo]);

  useEffect(() => {
    listDomains().then(d => setDomainOptions(d || [])).catch(() => {});
  }, []);

  const handleDomainSave = async () => {
    try {
      await updateRepoDomain(repoURL, domainValue);
      message.success('业务域已更新');
      setDomainEditing(false);
      await fetchRepo();
    } catch (e: any) {
      const detail = e?.response?.data?.error || e?.message || '';
      console.error('updateRepoDomain failed:', e);
      message.error('更新业务域失败' + (detail ? ': ' + detail : ''));
    }
  };

  const saveLayers = async (partialLayers: Partial<Layers>, mode: 'full' | 'merge' = 'full') => {
    setSaving(true);
    try {
      await updateRepoLayers(repoURL, partialLayers as Layers, mode);
      message.success('保存成功');
      await fetchRepo();
    } catch (e) {
      console.error('saveLayers failed:', e);
      message.error('保存失败');
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <Spin size="large" style={{ display: 'block', margin: '100px auto' }} />;
  if (!repo) return <Empty description="仓库不存在" />;

  const knowledge = (repo.layers.knowledge?.items || []).filter(
    (k: KnowledgeItem) => !['pattern', 'spec'].includes(k.type)
  );
  const patterns = repo.layers.patterns?.items || [];
  const specs = repo.layers.specs?.items || [];

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/repos')}>返回</Button>
      </Space>
      <Card
        title={
          <Space>
            <span style={{ fontSize: 18, fontWeight: 'bold' }}>{repo.name}</span>
            {domainEditing ? (
              <Space size={4}>
                <Select
                  style={{ width: 160 }}
                  size="small"
                  allowClear
                  showSearch
                  placeholder="选择或输入业务域"
                  value={domainValue || undefined}
                  onChange={(v) => setDomainValue(v || '')}
                  options={domainOptions.map(d => ({ label: d, value: d }))}
                />
                <Button size="small" type="primary" onClick={handleDomainSave}>保存</Button>
                <Button size="small" onClick={() => setDomainEditing(false)}>取消</Button>
              </Space>
            ) : (
              <Tag
                color={repo.domain ? 'blue' : 'default'}
                style={{ cursor: 'pointer' }}
                onClick={() => { setDomainValue(repo.domain || ''); setDomainEditing(true); }}
              >
                {repo.domain || '未设置业务域'} <EditOutlined />
              </Tag>
            )}
          </Space>
        }
        extra={<Text type="secondary" style={{ fontSize: 12 }}>{repo.url}</Text>}
      >
        <Tabs activeKey={activeTab} onChange={setActiveTab} items={[
          {
            key: 'rules',
            label: '开发规范',
            children: <RulesEditor
              content={repo.layers.rules?.content || ''}
              saving={saving}
              onSave={(content) => saveLayers({ rules: { content, updated_at: new Date().toISOString() } })}
            />,
          },
          {
            key: 'patterns',
            label: `代码模式 (${patterns.length})`,
            children: <PatternsEditor
              items={patterns}
              saving={saving}
              onSave={(items) => saveLayers({ patterns: { items, updated_at: new Date().toISOString() } })}
            />,
          },
          {
            key: 'knowledge',
            label: `领域知识 (${knowledge.length})`,
            children: <KnowledgeEditor
              items={knowledge}
              saving={saving}
              repoURL={repoURL}
              onSave={(items) => saveLayers({ knowledge: { items, updated_at: new Date().toISOString() } })}
              onRefresh={fetchRepo}
            />,
          },
          {
            key: 'specs',
            label: `任务规格 (${specs.length})`,
            children: <SpecsEditor
              items={specs}
              saving={saving}
              onSave={(items) => saveLayers({ specs: { items, updated_at: new Date().toISOString() } })}
            />,
          },
        ]} />
      </Card>
    </div>
  );
}

// ========== Rules Editor ==========
function RulesEditor({ content, saving, onSave }: {
  content: string; saving: boolean;
  onSave: (content: string) => void;
}) {
  const [editing, setEditing] = useState(false);
  const [value, setValue] = useState(content);

  useEffect(() => { setValue(content); }, [content]);

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        {editing ? (
          <>
            <Button type="primary" icon={<SaveOutlined />} loading={saving}
              onClick={() => { onSave(value); setEditing(false); }}>保存</Button>
            <Button onClick={() => { setEditing(false); setValue(content); }}>取消</Button>
          </>
        ) : (
          <Button icon={<EditOutlined />} onClick={() => setEditing(true)}>编辑</Button>
        )}
      </Space>
      {editing ? (
        <TextArea value={value} onChange={e => setValue(e.target.value)}
          rows={20} style={{ fontFamily: 'monospace', fontSize: 13 }} />
      ) : (
        <Card size="small" style={{ background: '#fafafa', padding: '4px 8px', fontSize: 13, lineHeight: 1.8 }}>
          {content ? <Markdown skipHtml>{content}</Markdown> : <Text type="secondary">暂无内容</Text>}
        </Card>
      )}
    </div>
  );
}

// ========== Patterns Editor ==========
function PatternsEditor({ items, saving, onSave }: {
  items: Pattern[]; saving: boolean;
  onSave: (items: Pattern[]) => void;
}) {
  const [editingItem, setEditingItem] = useState<Pattern | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [form] = Form.useForm();

  const openAdd = () => {
    setEditingItem(null);
    form.setFieldsValue({ id: '', name: '', description: '', filesText: '' });
    setModalOpen(true);
  };

  const openEdit = (item: Pattern) => {
    setEditingItem(item);
    const filesText = Object.entries(item.files || {})
      .map(([name, content]) => `--- ${name} ---\n${content}`)
      .join('\n\n');
    form.setFieldsValue({ id: item.id, name: item.name, description: item.description, filesText });
    setModalOpen(true);
  };

  const handleSave = () => {
    form.validateFields().then(values => {
      const files: Record<string, string> = {};
      if (values.filesText) {
        const parts = values.filesText.split(/^--- (.+?) ---$/m).filter(Boolean);
        for (let i = 0; i < parts.length - 1; i += 2) {
          files[parts[i].trim()] = parts[i + 1].trimStart();
        }
      }
      const newItem: Pattern = {
        id: values.id || values.name.toLowerCase().replace(/\s+/g, '-'),
        name: values.name,
        description: values.description || '',
        files,
      };
      let newItems: Pattern[];
      if (editingItem) {
        newItems = items.map(it => it.id === editingItem.id ? newItem : it);
      } else {
        newItems = [...items, newItem];
      }
      onSave(newItems);
      setModalOpen(false);
    });
  };

  const handleDelete = (item: Pattern) => {
    onSave(items.filter(it => it.id !== item.id));
  };

  return (
    <div>
      <Button icon={<PlusOutlined />} type="dashed" style={{ marginBottom: 16 }} onClick={openAdd}>
        添加代码模式
      </Button>
      {items.length === 0 ? <Empty description="暂无代码模式" /> : (
        <List dataSource={items} rowKey="id" renderItem={(item: Pattern) => (
          <List.Item actions={[
            <Button size="small" onClick={() => openEdit(item)}>编辑</Button>,
            <Popconfirm title="确认删除？" onConfirm={() => handleDelete(item)}>
              <Button size="small" danger icon={<DeleteOutlined />}>删除</Button>
            </Popconfirm>,
          ]}>
            <List.Item.Meta
              title={<Space><Text strong>{item.name}</Text>{item.id && <Tag>{item.id}</Tag>}</Space>}
              description={
                <div>
                  <div>{item.description}</div>
                  {item.files && Object.keys(item.files).length > 0 && (
                    <Space size={4} style={{ marginTop: 4 }}>
                      {Object.keys(item.files).map(f => <Tag key={f} color="geekblue">{f}</Tag>)}
                    </Space>
                  )}
                </div>
              }
            />
          </List.Item>
        )} />
      )}
      <Modal title={editingItem ? '编辑代码模式' : '添加代码模式'} open={modalOpen}
        onOk={handleSave} onCancel={() => setModalOpen(false)}
        width={800} confirmLoading={saving} okText="保存" cancelText="取消">
        <Form form={form} layout="vertical">
          <Form.Item name="id" label="ID（可选，留空自动生成）">
            <Input placeholder="api-handler" />
          </Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true, message: '请输入名称' }]}>
            <Input placeholder="标准 API Handler" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input placeholder="OpenResty 标准接口处理模板" />
          </Form.Item>
          <Form.Item name="filesText" label="代码文件（用 --- 文件名 --- 分隔多个文件）">
            <TextArea rows={15} style={{ fontFamily: 'monospace', fontSize: 12 }}
              placeholder={`--- handler.lua ---\nlocal _M = {}\n\nfunction _M.list(params)\n    -- TODO\nend\n\nreturn _M\n\n--- README.md ---\n## 使用说明\n复制此模板...`} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

// ========== Knowledge Item Card ==========
function KnowledgeItemCard({ item, onEdit, onDelete }: {
  item: KnowledgeItem;
  onEdit: (item: KnowledgeItem) => void;
  onDelete: (item: KnowledgeItem) => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const typeColor = (t: string) => {
    switch (t) {
      case 'pitfall': return 'red';
      case 'decision': return 'blue';
      case 'faq': return 'green';
      case 'pattern': return 'orange';
      case 'spec': return 'cyan';
      default: return undefined;
    }
  };
  const typeLabel = (t: string) => {
    switch (t) {
      case 'pitfall': return '踩坑';
      case 'decision': return '决策';
      case 'faq': return '常见问题';
      case 'pattern': return '代码模式';
      case 'spec': return '接口规范';
      default: return t || '未分类';
    }
  };
  const statusLabel = (s: string) => s === 'approved' ? '已审核' : s === 'pending' ? '待审核' : '自动生成';
  const isLong = (item.content || '').length > 200;

  return (
    <Card size="small" style={{ marginBottom: 12 }}
      styles={{ body: { padding: '12px 16px' } }}
    >
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
        <div style={{ flex: 1, minWidth: 0 }}>
          <Space size={8} wrap style={{ marginBottom: 8 }}>
            <Tag color={typeColor(item.type)}>{typeLabel(item.type)}</Tag>
            <Text strong style={{ fontSize: 15 }}>{item.title}</Text>
            {item.status && (
              <Tag color={item.status === 'approved' ? 'success' : item.status === 'pending' ? 'warning' : 'default'}>
                {statusLabel(item.status)}
              </Tag>
            )}
            {(item.hit_count > 0 || item.useful_count > 0) && (
              <Tooltip title={`被检索 ${item.hit_count || 0} 次，被采纳 ${item.useful_count || 0} 次`}>
                <Tag color={item.useful_count > 0 ? 'gold' : undefined} style={{ cursor: 'help' }}>
                  检索 {item.hit_count || 0} · 采纳 {item.useful_count || 0}
                </Tag>
              </Tooltip>
            )}
          </Space>
          <div style={{
            maxHeight: expanded ? 'none' : 150,
            overflow: 'hidden',
            position: 'relative',
            background: '#fafafa',
            borderRadius: 6,
            padding: '12px 16px',
            fontSize: 13,
            lineHeight: 1.8,
          }}>
            <Markdown skipHtml>{item.content}</Markdown>
            {!expanded && isLong && (
              <div style={{
                position: 'absolute', bottom: 0, left: 0, right: 0, height: 40,
                background: 'linear-gradient(transparent, #fafafa)',
              }} />
            )}
          </div>
          {isLong && (
            <Button type="link" size="small" style={{ padding: '4px 0', marginTop: 4 }}
              icon={expanded ? <UpOutlined /> : <DownOutlined />}
              onClick={() => setExpanded(!expanded)}
            >
              {expanded ? '收起' : '展开全文'}
            </Button>
          )}
          <div style={{ marginTop: 8, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <Space size={4} wrap>
              {item.tags?.map(tag => <Tag key={tag} color="processing">{tag}</Tag>)}
            </Space>
            {item.created_at && !item.created_at.startsWith('0001') && (
              <Text type="secondary" style={{ fontSize: 12 }}>
                {new Date(item.created_at).toLocaleString('zh-CN')}
              </Text>
            )}
          </div>
        </div>
        <Space size={4} style={{ marginLeft: 12, flexShrink: 0 }}>
          <Button size="small" icon={<EditOutlined />} onClick={() => onEdit(item)}>编辑</Button>
          <Popconfirm title="确认删除？" onConfirm={() => onDelete(item)}>
            <Button size="small" danger icon={<DeleteOutlined />}>删除</Button>
          </Popconfirm>
        </Space>
      </div>
    </Card>
  );
}

// ========== Knowledge Editor ==========
function KnowledgeEditor({ items, saving, repoURL, onSave, onRefresh }: {
  items: KnowledgeItem[]; saving: boolean; repoURL: string;
  onSave: (items: KnowledgeItem[]) => void;
  onRefresh: () => void;
}) {
  const [editingItem, setEditingItem] = useState<KnowledgeItem | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set());
  const [form] = Form.useForm();

  const openAdd = () => {
    setEditingItem(null);
    form.setFieldsValue({ id: '', type: 'pitfall', title: '', content: '', tags: '', status: 'approved' });
    setModalOpen(true);
  };

  const openEdit = (item: KnowledgeItem) => {
    setEditingItem(item);
    form.setFieldsValue({
      id: item.id, type: item.type, title: item.title,
      content: item.content, tags: (item.tags || []).join(', '), status: item.status || 'approved',
    });
    setModalOpen(true);
  };

  const handleSave = () => {
    form.validateFields().then(values => {
      const newItem: KnowledgeItem = {
        id: values.id || `k-${Date.now()}`,
        type: values.type,
        title: values.title,
        content: values.content,
        tags: values.tags ? values.tags.split(',').map((t: string) => t.trim()).filter(Boolean) : [],
        status: values.status,
        hit_count: editingItem?.hit_count || 0,
        useful_count: editingItem?.useful_count || 0,
        created_at: editingItem?.created_at || new Date().toISOString(),
      };
      let newItems: KnowledgeItem[];
      if (editingItem) {
        newItems = items.map(it => it.id === editingItem.id ? newItem : it);
      } else {
        newItems = [...items, newItem];
      }
      onSave(newItems);
      setModalOpen(false);
    });
  };

  const handleDelete = async (item: KnowledgeItem) => {
    try {
      await deleteKnowledgeItem(repoURL, item.id);
      message.success('删除成功');
      onRefresh();
    } catch (e) {
      console.error('deleteKnowledgeItem failed:', e);
      message.error('删除失败');
    }
  };

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        <Button icon={<PlusOutlined />} type="dashed" onClick={openAdd}>添加知识条目</Button>
        {items.length > 0 && (
          <>
            <Button
              size="small"
              onClick={() => {
                if (selectedIds.size === items.length) {
                  setSelectedIds(new Set());
                } else {
                  setSelectedIds(new Set(items.map(i => i.id)));
                }
              }}
            >
              {selectedIds.size === items.length ? '取消全选' : '全选'}
            </Button>
            {selectedIds.size > 0 && (
              <Popconfirm title={`确认删除 ${selectedIds.size} 条知识？`} onConfirm={async () => {
                for (const id of selectedIds) {
                  try { await deleteKnowledgeItem(repoURL, id); } catch { /* skip */ }
                }
                setSelectedIds(new Set());
                message.success(`已删除 ${selectedIds.size} 条`);
                onRefresh();
              }}>
                <Button size="small" danger icon={<DeleteOutlined />}>
                  删除选中 ({selectedIds.size})
                </Button>
              </Popconfirm>
            )}
          </>
        )}
      </Space>
      {items.length === 0 ? <Empty description="暂无领域知识" /> : (
        items.map(item => (
          <div key={item.id} style={{ display: 'flex', alignItems: 'flex-start', gap: 8 }}>
            <input
              type="checkbox"
              checked={selectedIds.has(item.id)}
              onChange={(e) => {
                const next = new Set(selectedIds);
                if (e.target.checked) { next.add(item.id); } else { next.delete(item.id); }
                setSelectedIds(next);
              }}
              style={{ marginTop: 16, flexShrink: 0 }}
            />
            <div style={{ flex: 1 }}>
              <KnowledgeItemCard item={item} onEdit={openEdit} onDelete={handleDelete} />
            </div>
          </div>
        ))
      )}
      <Modal title={editingItem ? '编辑知识条目' : '添加知识条目'} open={modalOpen}
        onOk={handleSave} onCancel={() => setModalOpen(false)}
        width={700} confirmLoading={saving} okText="保存" cancelText="取消">
        <Form form={form} layout="vertical">
          <Form.Item name="id" label="ID（可选，留空自动生成）">
            <Input placeholder="k-001" />
          </Form.Item>
          <Form.Item name="type" label="类型" rules={[{ required: true }]}>
            <Select options={[
              { label: 'Pitfall（踩坑）', value: 'pitfall' },
              { label: 'Decision（决策）', value: 'decision' },
              { label: 'FAQ（常见问题）', value: 'faq' },
              { label: 'Pattern（代码模式）', value: 'pattern' },
              { label: 'Spec（接口规范）', value: 'spec' },
            ]} />
          </Form.Item>
          <Form.Item name="title" label="标题" rules={[{ required: true, message: '请输入标题' }]}>
            <Input placeholder="ngx.sleep 在 init_by_lua 阶段不可用" />
          </Form.Item>
          <Form.Item name="content" label="内容 (Markdown)" rules={[{ required: true, message: '请输入内容' }]}>
            <TextArea rows={10} maxLength={MAX_CONTENT_LENGTH} showCount style={{ fontFamily: 'monospace', fontSize: 13 }} placeholder="支持 Markdown 格式..." />
          </Form.Item>
          <Form.Item name="tags" label="标签（逗号分隔）">
            <Input placeholder="openresty, ngx-phase, lua" />
          </Form.Item>
          <Form.Item name="status" label="状态">
            <Select options={[
              { label: '已审核 (approved)', value: 'approved' },
              { label: '待审核 (pending)', value: 'pending' },
              { label: '自动生成 (auto)', value: 'auto' },
            ]} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

// ========== Specs Editor ==========
function SpecsEditor({ items, saving, onSave }: {
  items: Spec[]; saving: boolean;
  onSave: (items: Spec[]) => void;
}) {
  const [editingItem, setEditingItem] = useState<Spec | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [form] = Form.useForm();

  const openAdd = () => {
    setEditingItem(null);
    form.setFieldsValue({ id: '', title: '', content: '', status: 'active' });
    setModalOpen(true);
  };

  const openEdit = (item: Spec) => {
    setEditingItem(item);
    form.setFieldsValue({
      id: item.id, title: item.title, content: item.content, status: item.status || 'active',
    });
    setModalOpen(true);
  };

  const handleSave = () => {
    form.validateFields().then(values => {
      const newItem: Spec = {
        id: values.id || `spec-${Date.now()}`,
        title: values.title,
        content: values.content,
        status: values.status,
        created_at: editingItem?.created_at || new Date().toISOString(),
      };
      let newItems: Spec[];
      if (editingItem) {
        newItems = items.map(it => it.id === editingItem.id ? newItem : it);
      } else {
        newItems = [...items, newItem];
      }
      onSave(newItems);
      setModalOpen(false);
    });
  };

  const handleDelete = (item: Spec) => {
    onSave(items.filter(it => it.id !== item.id));
  };

  return (
    <div>
      <Button icon={<PlusOutlined />} type="dashed" style={{ marginBottom: 16 }} onClick={openAdd}>
        添加任务规格
      </Button>
      {items.length === 0 ? <Empty description="暂无任务规格" /> : (
        <List dataSource={items} rowKey="id" renderItem={(item: Spec) => (
          <List.Item actions={[
            <Button size="small" onClick={() => openEdit(item)}>编辑</Button>,
            <Popconfirm title="确认删除？" onConfirm={() => handleDelete(item)}>
              <Button size="small" danger icon={<DeleteOutlined />}>删除</Button>
            </Popconfirm>,
          ]}>
            <List.Item.Meta
              title={
                <Space>
                  <Text strong>{item.title || item.id}</Text>
                  {item.status && (
                    <Tag color={item.status === 'active' ? 'processing' : 'default'}>{item.status}</Tag>
                  )}
                </Space>
              }
              description={
                <div style={{
                  fontSize: 13, maxHeight: 200, lineHeight: 1.8,
                  overflow: 'auto', background: '#fafafa', padding: 12, borderRadius: 4,
                }}>
                  <Markdown skipHtml>{item.content}</Markdown>
                </div>
              }
            />
          </List.Item>
        )} />
      )}
      <Modal title={editingItem ? '编辑任务规格' : '添加任务规格'} open={modalOpen}
        onOk={handleSave} onCancel={() => setModalOpen(false)}
        width={800} confirmLoading={saving} okText="保存" cancelText="取消">
        <Form form={form} layout="vertical">
          <Form.Item name="id" label="ID（可选，留空自动生成）">
            <Input placeholder="spec-001" />
          </Form.Item>
          <Form.Item name="title" label="标题" rules={[{ required: true, message: '请输入标题' }]}>
            <Input placeholder="支付回调接口" />
          </Form.Item>
          <Form.Item name="content" label="内容 (Markdown)" rules={[{ required: true, message: '请输入内容' }]}>
            <TextArea rows={15} maxLength={MAX_CONTENT_LENGTH} showCount style={{ fontFamily: 'monospace', fontSize: 12 }}
              placeholder="## 需求&#10;...&#10;&#10;## 技术方案&#10;..." />
          </Form.Item>
          <Form.Item name="status" label="状态">
            <Select options={[
              { label: '进行中 (active)', value: 'active' },
              { label: '已归档 (archived)', value: 'archived' },
            ]} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
