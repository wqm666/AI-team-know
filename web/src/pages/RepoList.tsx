import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Table, Card, Tag, Space, Button, Select, Popconfirm, message, Typography, Input, Modal } from 'antd';
import { DeleteOutlined, EyeOutlined, PlusOutlined } from '@ant-design/icons';
import { listRepos, listDomains, deleteRepo, createDomain } from '../api/client';
import { DEFAULT_PAGE_SIZE } from '../constants';
import type { Repo } from '../types';

const { Text } = Typography;

export default function RepoList() {
  const [repos, setRepos] = useState<Repo[]>([]);
  const [domains, setDomains] = useState<string[]>([]);
  const [selectedDomain, setSelectedDomain] = useState<string | undefined>();
  const [loading, setLoading] = useState(false);
  const [addDomainOpen, setAddDomainOpen] = useState(false);
  const [newDomain, setNewDomain] = useState('');
  const navigate = useNavigate();

  const fetchData = async () => {
    setLoading(true);
    try {
      const [repoResult, domainResult] = await Promise.allSettled([
        listRepos(selectedDomain),
        listDomains(),
      ]);
      setRepos(repoResult.status === 'fulfilled' ? (repoResult.value || []) : []);
      setDomains(domainResult.status === 'fulfilled' ? (domainResult.value || []) : []);
      if (repoResult.status === 'rejected') {
        message.error('加载仓库列表失败');
      }
    } catch (e) {
      message.error('加载数据失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchData(); }, [selectedDomain]);

  const handleDelete = async (repoURL: string) => {
    try {
      await deleteRepo(repoURL);
      message.success('删除成功');
      fetchData();
    } catch {
      message.error('删除失败');
    }
  };

  const handleCreateDomain = async () => {
    if (!newDomain.trim()) return;
    try {
      await createDomain(newDomain.trim());
      message.success(`业务域 "${newDomain.trim()}" 已创建`);
      setAddDomainOpen(false);
      setNewDomain('');
      fetchData();
    } catch {
      message.error('创建业务域失败');
    }
  };

  const countItems = (repo: Repo) => {
    const rules = repo.layers.rules?.content ? 1 : 0;
    const patterns = repo.layers.patterns?.items?.length || 0;
    const knowledge = repo.layers.knowledge?.items?.length || 0;
    const specs = repo.layers.specs?.items?.length || 0;
    return { rules, patterns, knowledge, specs };
  };

  const columns = [
    {
      title: '仓库名',
      dataIndex: 'name',
      key: 'name',
      render: (name: string, record: Repo) => (
        <a onClick={() => navigate(`/repos/${encodeURIComponent(record.url)}`)}>{name}</a>
      ),
    },
    {
      title: '业务域',
      dataIndex: 'domain',
      key: 'domain',
      render: (domain: string) => domain ? <Tag color="blue">{domain}</Tag> : <Text type="secondary">-</Text>,
    },
    {
      title: '物料概况',
      key: 'layers',
      render: (_: unknown, record: Repo) => {
        const c = countItems(record);
        return (
          <Space size={4}>
            {c.rules > 0 && <Tag color="green">规范</Tag>}
            {c.patterns > 0 && <Tag color="orange">模式 {c.patterns}</Tag>}
            {c.knowledge > 0 && <Tag color="purple">知识 {c.knowledge}</Tag>}
            {c.specs > 0 && <Tag color="cyan">SPEC {c.specs}</Tag>}
            {c.rules === 0 && c.patterns === 0 && c.knowledge === 0 && c.specs === 0 && (
              <Text type="secondary">空</Text>
            )}
          </Space>
        );
      },
    },
    {
      title: '更新时间',
      dataIndex: 'updated_at',
      key: 'updated_at',
      render: (t: string) => {
        if (!t || t.startsWith('0001')) return '-';
        return new Date(t).toLocaleString('zh-CN');
      },
    },
    {
      title: '更新人',
      dataIndex: 'updated_by',
      key: 'updated_by',
      render: (v: string) => v || '-',
    },
    {
      title: '操作',
      key: 'action',
      render: (_: unknown, record: Repo) => (
        <Space>
          <Button
            type="link" size="small" icon={<EyeOutlined />}
            onClick={() => navigate(`/repos/${encodeURIComponent(record.url)}`)}
          >
            查看
          </Button>
          <Popconfirm title="确认删除？" onConfirm={() => handleDelete(record.url)}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <>
    <Card
      title="仓库列表"
      extra={
        <Space>
          <Select
            allowClear
            placeholder="筛选业务域"
            style={{ width: 200 }}
            value={selectedDomain}
            onChange={setSelectedDomain}
            options={domains.map(d => ({ label: d, value: d }))}
          />
          <Button icon={<PlusOutlined />} onClick={() => setAddDomainOpen(true)}>
            添加业务域
          </Button>
        </Space>
      }
    >
      <Table
        rowKey="id"
        loading={loading}
        dataSource={repos}
        columns={columns}
        pagination={{ pageSize: DEFAULT_PAGE_SIZE }}
      />
    </Card>

    <Modal
      title="添加业务域"
      open={addDomainOpen}
      onOk={handleCreateDomain}
      onCancel={() => { setAddDomainOpen(false); setNewDomain(''); }}
      okText="创建"
      cancelText="取消"
      okButtonProps={{ disabled: !newDomain.trim() }}
    >
      <Input
        placeholder="输入业务域名称（如 payment、user-center）"
        value={newDomain}
        onChange={e => setNewDomain(e.target.value)}
        onPressEnter={handleCreateDomain}
      />
    </Modal>
    </>
  );
}
