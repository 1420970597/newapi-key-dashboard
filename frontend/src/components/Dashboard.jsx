import React, { useState, useEffect, useRef } from 'react';
import { Layout, Toast, Typography } from '@douyinfe/semi-ui';
import GroupSelector from './GroupSelector';
import StatsOverview from './StatsOverview';
import ModelLatencyCard from './ModelLatencyCard';
import LatencyChart from './LatencyChart';
import { SkeletonGrid, SkeletonOverview } from './SkeletonCard';
import { fetchGroupStats } from '../api/client';

const { Header, Content } = Layout;
const { Title, Text } = Typography;

const Dashboard = () => {
  const [selectedGroup, setSelectedGroup] = useState('claude-code-慢速');
  const [stats, setStats] = useState(null);
  const [initialLoading, setInitialLoading] = useState(true);
  const [updateKey, setUpdateKey] = useState(0); // 用于触发动画
  const groups = ['claude-code-慢速', 'claude-code-高速'];
  const prevStatsRef = useRef(null);

  const loadStats = async (isInitial = false) => {
    try {
      const data = await fetchGroupStats(selectedGroup);

      // 检查数据是否有变化，用于触发更新动画
      if (prevStatsRef.current && JSON.stringify(prevStatsRef.current) !== JSON.stringify(data)) {
        setUpdateKey(prev => prev + 1);
      }
      prevStatsRef.current = data;

      setStats(data);
    } catch (error) {
      Toast.error('加载统计数据失败: ' + error.message);
    } finally {
      if (isInitial) {
        setInitialLoading(false);
      }
    }
  };

  useEffect(() => {
    setInitialLoading(true);
    setStats(null);
    loadStats(true);

    // 每60秒静默刷新（不显示loading）
    const interval = setInterval(() => loadStats(false), 60000);
    return () => clearInterval(interval);
  }, [selectedGroup]);

  return (
    <Layout className="min-h-screen" style={{ backgroundColor: 'var(--semi-color-bg-0)' }}>
      <Header style={{
        backgroundColor: 'var(--semi-color-bg-1)',
        borderBottom: '1px solid var(--semi-color-border)',
        padding: '20px 24px'
      }}>
        <div className="container mx-auto">
          <Title heading={2} style={{ margin: 0, color: 'var(--semi-color-text-0)', fontSize: '28px' }}>
            模型首字延迟监控
          </Title>
          <Text style={{ fontSize: '15px', color: 'var(--semi-color-text-2)', marginTop: '4px', display: 'block' }}>
            实时监控各模型平均首字响应时间
          </Text>
        </div>
      </Header>

      <Content style={{ padding: '24px' }}>
        <div className="container mx-auto" style={{ maxWidth: '1400px' }}>
          <GroupSelector
            groups={groups}
            selected={selectedGroup}
            onChange={setSelectedGroup}
          />

          {initialLoading ? (
            <>
              {/* 骨架屏加载状态 */}
              <SkeletonOverview />
              <SkeletonGrid count={4} />
            </>
          ) : stats ? (
            <>
              {/* 统计概览 - 带淡入动画 */}
              <div className="animate-fade-in-up">
                <StatsOverview stats={stats} updateKey={updateKey} />
              </div>

              {/* 模型卡片网格 - 错开淡入动画 */}
              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fill, minmax(340px, 1fr))',
                gap: '20px',
                marginTop: '24px'
              }}>
                {stats.models?.map((model, index) => (
                  <div
                    key={model.model_name}
                    className={`animate-fade-in-up animate-delay-${Math.min(index + 1, 5)}`}
                  >
                    <ModelLatencyCard model={model} updateKey={updateKey} />
                  </div>
                ))}
              </div>

              {/* 图表区域 - 淡入动画 */}
              <div className="animate-fade-in-up animate-delay-3">
                <LatencyChart groupName={selectedGroup} />
              </div>
            </>
          ) : (
            <div style={{ textAlign: 'center', padding: '48px' }}>
              <Text style={{ fontSize: '16px' }}>暂无数据</Text>
            </div>
          )}
        </div>
      </Content>
    </Layout>
  );
};

export default Dashboard;
