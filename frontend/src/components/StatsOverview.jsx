import React, { useEffect, useState } from 'react';
import { Card, Avatar, Typography } from '@douyinfe/semi-ui';
import { IconActivity } from '@douyinfe/semi-icons';

const { Text } = Typography;

const StatsOverview = ({ stats, updateKey }) => {
  const [animateClass, setAnimateClass] = useState('');

  // 数据更新时触发动画
  useEffect(() => {
    if (updateKey > 0) {
      setAnimateClass('animate-number-update');
      const timer = setTimeout(() => setAnimateClass(''), 400);
      return () => clearTimeout(timer);
    }
  }, [updateKey]);

  if (!stats || !stats.models || stats.models.length === 0) {
    return null;
  }

  const totalModels = stats.models.length;
  const avgLatency = stats.models.reduce((sum, m) => sum + m.avg_latency_sec, 0) / totalModels;
  const fastestModel = stats.models[0];
  const slowestModel = stats.models[stats.models.length - 1];

  const cards = [
    {
      title: '监控模型',
      value: totalModels,
      icon: <IconActivity />,
      color: 'blue',
    },
    {
      title: '平均延迟',
      value: avgLatency.toFixed(2) + ' s',
      icon: <IconActivity />,
      color: 'cyan',
    },
    {
      title: '最快模型',
      value: fastestModel?.model_name.substring(0, 20) + (fastestModel?.model_name.length > 20 ? '...' : ''),
      subtitle: fastestModel?.avg_latency_sec.toFixed(2) + ' s',
      icon: <IconActivity />,
      color: 'green',
    },
    {
      title: '最慢模型',
      value: slowestModel?.model_name.substring(0, 20) + (slowestModel?.model_name.length > 20 ? '...' : ''),
      subtitle: slowestModel?.avg_latency_sec.toFixed(2) + ' s',
      icon: <IconActivity />,
      color: 'red',
    },
  ];

  return (
    <div style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(260px, 1fr))',
      gap: '20px',
      marginBottom: '24px'
    }}>
      {cards.map((card, idx) => (
        <Card
          key={idx}
          className={`card-hover-effect animate-fade-in-up animate-delay-${idx + 1}`}
          style={{
            border: '1px solid var(--semi-color-border)',
            borderRadius: '12px',
          }}
          bodyStyle={{ padding: '24px' }}
        >
          <div style={{ display: 'flex', alignItems: 'center' }}>
            <Avatar color={card.color} size="large">
              {card.icon}
            </Avatar>
            <div style={{ marginLeft: '16px', flex: 1, minWidth: 0 }}>
              <Text style={{
                display: 'block',
                marginBottom: '6px',
                fontSize: '14px',
                color: 'var(--semi-color-text-2)'
              }}>
                {card.title}
              </Text>
              <Text
                strong
                className={animateClass}
                style={{
                  display: 'block',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                  fontSize: '20px',
                  lineHeight: '1.3'
                }}
              >
                {card.value}
              </Text>
              {card.subtitle && (
                <Text
                  className={animateClass}
                  style={{
                    display: 'block',
                    marginTop: '4px',
                    fontSize: '14px',
                    color: 'var(--semi-color-text-2)',
                    fontFamily: 'monospace'
                  }}
                >
                  {card.subtitle}
                </Text>
              )}
            </div>
          </div>
        </Card>
      ))}
    </div>
  );
};

export default StatsOverview;
