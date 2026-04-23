import { useEffect, useState } from 'react';
import { Card, Button, Input, message, Space, Tabs, Empty } from 'antd';
import { SaveOutlined, EditOutlined } from '@ant-design/icons';
import Markdown from 'react-markdown';
import { getGlobal, saveGlobal } from '../api/client';

const { TextArea } = Input;

export default function GlobalConfig() {
  const [rulesContent, setRulesContent] = useState('');
  const [editValue, setEditValue] = useState('');
  const [editing, setEditing] = useState(false);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);

  const fetchGlobal = async () => {
    setLoading(true);
    try {
      const data = await getGlobal();
      setRulesContent(data?.rules?.content || '');
    } catch {
      // Global might not exist yet — that's ok
      setRulesContent('');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchGlobal(); }, []);

  const handleSave = async () => {
    setSaving(true);
    try {
      await saveGlobal({
        rules: { content: editValue, updated_at: new Date().toISOString() },
      });
      setRulesContent(editValue);
      message.success('全局配置已保存');
      setEditing(false);
    } catch {
      message.error('保存失败');
    } finally {
      setSaving(false);
    }
  };

  const tabItems = [
    {
      key: 'rules',
      label: '全局开发规范',
      children: (
        <div>
          <Space style={{ marginBottom: 16 }}>
            {editing ? (
              <>
                <Button type="primary" icon={<SaveOutlined />} loading={saving} onClick={handleSave}>
                  保存
                </Button>
                <Button onClick={() => setEditing(false)}>取消</Button>
              </>
            ) : (
              <Button icon={<EditOutlined />} onClick={() => { setEditValue(rulesContent); setEditing(true); }}>编辑</Button>
            )}
          </Space>
          {editing ? (
            <TextArea
              value={editValue}
              onChange={e => setEditValue(e.target.value)}
              rows={20}
              style={{ fontFamily: 'monospace' }}
              placeholder="在此输入全团队共享的开发规范..."
            />
          ) : (
            rulesContent ? (
              <Card size="small" style={{ background: '#fafafa', padding: '4px 8px', fontSize: 13, lineHeight: 1.8 }}>
                <Markdown>{rulesContent}</Markdown>
              </Card>
            ) : (
              <Empty description="暂无全局规范，点击编辑添加" />
            )
          )}
        </div>
      ),
    },
  ];

  return (
    <Card title="全局配置" loading={loading}>
      <Tabs items={tabItems} />
    </Card>
  );
}
