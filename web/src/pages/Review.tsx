import { useState, useEffect, useCallback } from 'react';
import {
  Card, Table, Tag, Space, Button, Modal, Form, Input, message,
  Popconfirm, Empty, Badge, Tooltip, Tabs,
} from 'antd';
import {
  CheckCircleOutlined, CloseCircleOutlined, EditOutlined,
  ReloadOutlined, EyeOutlined, RollbackOutlined, DeleteOutlined,
} from '@ant-design/icons';
import ReactMarkdown from 'react-markdown';
import type { KnowledgeItem } from '../types';
import { DEFAULT_PAGE_SIZE } from '../constants';
import { listKnowledge, approveKnowledge, rejectKnowledge, editAndApprove, revokeKnowledge, deleteKnowledgeById } from '../api/client';

const TYPE_CONFIG: Record<string, { color: string; label: string }> = {
  pitfall: { color: 'red', label: '踩坑' },
  decision: { color: 'blue', label: '决策' },
  faq: { color: 'green', label: '常见问题' },
  pattern: { color: 'orange', label: '代码模式' },
  spec: { color: 'cyan', label: '接口规范' },
};

const STATUS_CONFIG: Record<string, { color: string; label: string }> = {
  auto: { color: 'orange', label: '待审核' },
  approved: { color: 'green', label: '已通过' },
  rejected: { color: 'red', label: '已拒绝' },
};

const STATUS_TABS = [
  { key: '', label: '全部' },
  { key: 'auto', label: '待审核' },
  { key: 'approved', label: '已通过' },
  { key: 'rejected', label: '已拒绝' },
];

export default function Review() {
  const [items, setItems] = useState<KnowledgeItem[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(1);
  const [statusFilter, setStatusFilter] = useState('');
  const pageSize = DEFAULT_PAGE_SIZE;

  const [tabCounts, setTabCounts] = useState<Record<string, number>>({});

  const [previewItem, setPreviewItem] = useState<KnowledgeItem | null>(null);
  const [editItem, setEditItem] = useState<KnowledgeItem | null>(null);
  const [editModalOpen, setEditModalOpen] = useState(false);
  const [form] = Form.useForm();

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const res = await listKnowledge({ status: statusFilter || undefined, limit: pageSize, offset: (page - 1) * pageSize });
      setItems(res.items || []);
      setTotal(res.total);
    } catch (e: any) {
      message.error('加载知识列表失败: ' + (e.message || e));
    } finally {
      setLoading(false);
    }
  }, [page, statusFilter]);

  const fetchCounts = useCallback(async () => {
    try {
      const [all, auto, approved, rejected] = await Promise.all([
        listKnowledge({ limit: 1, offset: 0 }),
        listKnowledge({ status: 'auto', limit: 1, offset: 0 }),
        listKnowledge({ status: 'approved', limit: 1, offset: 0 }),
        listKnowledge({ status: 'rejected', limit: 1, offset: 0 }),
      ]);
      setTabCounts({
        '': all.total,
        auto: auto.total,
        approved: approved.total,
        rejected: rejected.total,
      });
    } catch {
      // ignore count errors
    }
  }, []);

  useEffect(() => { fetchData(); }, [fetchData]);
  useEffect(() => { fetchCounts(); }, [fetchCounts]);

  const handleApprove = async (id: string) => {
    try {
      await approveKnowledge(id);
      message.success('已通过');
      fetchData();
      fetchCounts();
    } catch (e: any) {
      message.error('操作失败: ' + (e.message || e));
    }
  };

  const handleReject = async (id: string) => {
    try {
      await rejectKnowledge(id);
      message.success('已拒绝');
      fetchData();
      fetchCounts();
    } catch (e: any) {
      message.error('操作失败: ' + (e.message || e));
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await deleteKnowledgeById(id);
      message.success('已删除');
      fetchData();
      fetchCounts();
    } catch (e: any) {
      message.error('删除失败: ' + (e.message || e));
    }
  };

  const handleRevoke = async (id: string) => {
    try {
      await revokeKnowledge(id);
      message.success('已撤回到待审核');
      fetchData();
      fetchCounts();
    } catch (e: any) {
      message.error('操作失败: ' + (e.message || e));
    }
  };

  const openEdit = (item: KnowledgeItem) => {
    setEditItem(item);
    form.setFieldsValue({
      title: item.title,
      content: item.content,
      tags: item.tags?.join(', ') || '',
    });
    setEditModalOpen(true);
  };

  const handleEditAndApprove = async () => {
    try {
      const values = await form.validateFields();
      const tags = values.tags
        ? values.tags.split(',').map((t: string) => t.trim()).filter(Boolean)
        : [];
      await editAndApprove(editItem!.id, {
        title: values.title,
        content: values.content,
        tags,
      });
      message.success('已修改并通过');
      setEditModalOpen(false);
      setEditItem(null);
      fetchData();
      fetchCounts();
    } catch (e: any) {
      if (e.errorFields) return;
      message.error('操作失败: ' + (e.message || e));
    }
  };

  const handleTabChange = (key: string) => {
    setStatusFilter(key);
    setPage(1);
  };

  const columns = [
    {
      title: '类型',
      dataIndex: 'type',
      width: 100,
      render: (type: string) => {
        const cfg = TYPE_CONFIG[type] || { color: 'default', label: type };
        return <Tag color={cfg.color}>{cfg.label}</Tag>;
      },
    },
    {
      title: '标题',
      dataIndex: 'title',
      ellipsis: true,
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (status: string) => {
        const cfg = STATUS_CONFIG[status] || { color: 'default', label: status };
        return <Tag color={cfg.color}>{cfg.label}</Tag>;
      },
    },
    {
      title: '标签',
      dataIndex: 'tags',
      width: 180,
      render: (tags: string[]) =>
        tags?.length ? tags.map(t => <Tag key={t}>{t}</Tag>) : '-',
    },
    {
      title: '命中/有用',
      width: 100,
      render: (_: any, record: KnowledgeItem) => (
        <Tooltip title={`搜索命中 ${record.hit_count} 次, 反馈有用 ${record.useful_count} 次`}>
          <span>{record.hit_count} / {record.useful_count}</span>
        </Tooltip>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 170,
      render: (v: string) => v ? new Date(v).toLocaleString('zh-CN') : '-',
    },
    {
      title: '操作',
      width: 280,
      render: (_: any, record: KnowledgeItem) => (
        <Space>
          <Tooltip title="查看详情">
            <Button
              type="link"
              size="small"
              icon={<EyeOutlined />}
              onClick={() => setPreviewItem(record)}
            />
          </Tooltip>
          {record.status !== 'approved' && (
            <Tooltip title="通过">
              <Popconfirm
                title="确认通过此知识？"
                description="通过后将对所有团队成员的搜索可见"
                onConfirm={() => handleApprove(record.id)}
              >
                <Button type="link" size="small" icon={<CheckCircleOutlined />} style={{ color: '#52c41a' }} />
              </Popconfirm>
            </Tooltip>
          )}
          <Tooltip title="修改并通过">
            <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(record)} />
          </Tooltip>
          {record.status !== 'rejected' && (
            <Tooltip title="拒绝">
              <Popconfirm
                title="确认拒绝此知识？"
                description="拒绝后该条目将不会出现在搜索结果中"
                onConfirm={() => handleReject(record.id)}
              >
                <Button type="link" size="small" icon={<CloseCircleOutlined />} danger />
              </Popconfirm>
            </Tooltip>
          )}
          {record.status !== 'auto' && (
            <Tooltip title="撤回到待审核">
              <Popconfirm
                title="确认撤回此知识到待审核？"
                description="撤回后该条目将从搜索结果中移除，等待重新审核"
                onConfirm={() => handleRevoke(record.id)}
              >
                <Button type="link" size="small" icon={<RollbackOutlined />} style={{ color: '#faad14' }} />
              </Popconfirm>
            </Tooltip>
          )}
          <Tooltip title="删除">
            <Popconfirm
              title="确认永久删除此知识？"
              description="删除后无法恢复"
              onConfirm={() => handleDelete(record.id)}
            >
              <Button type="link" size="small" icon={<DeleteOutlined />} danger />
            </Popconfirm>
          </Tooltip>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Card
        title="知识审核"
        extra={
          <Button icon={<ReloadOutlined />} onClick={() => { fetchData(); fetchCounts(); }} loading={loading}>
            刷新
          </Button>
        }
      >
        <Tabs
          activeKey={statusFilter}
          onChange={handleTabChange}
          items={STATUS_TABS.map(tab => ({
            key: tab.key,
            label: (
              <Space>
                {tab.label}
                {tabCounts[tab.key] !== undefined && (
                  <Badge
                    count={tabCounts[tab.key]}
                    style={{
                      backgroundColor: tab.key === 'auto' && tabCounts[tab.key] > 0
                        ? '#faad14'
                        : tab.key === '' ? '#1677ff' : '#d9d9d9',
                    }}
                    showZero
                    overflowCount={999}
                  />
                )}
              </Space>
            ),
          }))}
        />
        {total === 0 && !loading ? (
          <Empty description={statusFilter ? `暂无${STATUS_CONFIG[statusFilter]?.label || ''}的知识条目` : '暂无知识条目'} />
        ) : (
          <Table
            dataSource={items}
            columns={columns}
            rowKey="id"
            loading={loading}
            size="middle"
            pagination={{
              current: page,
              pageSize,
              total,
              onChange: setPage,
              showTotal: (t) => `共 ${t} 条`,
              showSizeChanger: false,
            }}
          />
        )}
      </Card>

      {/* 详情预览 Modal */}
      <Modal
        title={previewItem ? `[${TYPE_CONFIG[previewItem.type]?.label || previewItem.type}] ${previewItem.title}` : ''}
        open={!!previewItem}
        onCancel={() => setPreviewItem(null)}
        footer={
          previewItem ? (
            <Space>
              <Button onClick={() => setPreviewItem(null)}>关闭</Button>
              <Button onClick={() => { openEdit(previewItem); setPreviewItem(null); }}>
                修改并通过
              </Button>
              {previewItem.status !== 'rejected' && (
                <Popconfirm
                  title="确认拒绝？"
                  onConfirm={() => { handleReject(previewItem.id); setPreviewItem(null); }}
                >
                  <Button danger>拒绝</Button>
                </Popconfirm>
              )}
              {previewItem.status !== 'approved' && (
                <Popconfirm
                  title="确认通过？"
                  onConfirm={() => { handleApprove(previewItem.id); setPreviewItem(null); }}
                >
                  <Button type="primary">通过</Button>
                </Popconfirm>
              )}
              {previewItem.status !== 'auto' && (
                <Popconfirm
                  title="确认撤回到待审核？"
                  onConfirm={() => { handleRevoke(previewItem.id); setPreviewItem(null); }}
                >
                  <Button style={{ color: '#faad14', borderColor: '#faad14' }}>撤回待审核</Button>
                </Popconfirm>
              )}
            </Space>
          ) : null
        }
        width={700}
      >
        {previewItem && (
          <div>
            <div style={{ marginBottom: 12 }}>
              <Space>
                <Tag color={TYPE_CONFIG[previewItem.type]?.color}>{TYPE_CONFIG[previewItem.type]?.label}</Tag>
                <Tag color={STATUS_CONFIG[previewItem.status]?.color}>{STATUS_CONFIG[previewItem.status]?.label}</Tag>
                {previewItem.tags?.map(t => <Tag key={t}>{t}</Tag>)}
              </Space>
            </div>
            <div style={{
              background: '#fafafa', padding: 16, borderRadius: 8,
              border: '1px solid #f0f0f0', maxHeight: 400, overflow: 'auto',
            }}>
              <ReactMarkdown skipHtml>{previewItem.content}</ReactMarkdown>
            </div>
            <div style={{ marginTop: 12, color: '#999', fontSize: 12 }}>
              ID: {previewItem.id} · 命中 {previewItem.hit_count} 次 · 有用 {previewItem.useful_count} 次 · 创建于 {new Date(previewItem.created_at).toLocaleString('zh-CN')}
            </div>
          </div>
        )}
      </Modal>

      {/* 编辑并通过 Modal */}
      <Modal
        title="修改并通过"
        open={editModalOpen}
        onCancel={() => { setEditModalOpen(false); setEditItem(null); }}
        onOk={handleEditAndApprove}
        okText="修改并通过"
        cancelText="取消"
        width={700}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="title" label="标题" rules={[{ required: true, message: '请输入标题' }]}>
            <Input />
          </Form.Item>
          <Form.Item name="content" label="内容" rules={[{ required: true, message: '请输入内容' }]}>
            <Input.TextArea rows={10} />
          </Form.Item>
          <Form.Item name="tags" label="标签（逗号分隔）">
            <Input placeholder="如: redis, cache, openresty" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
