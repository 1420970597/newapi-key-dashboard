import React from 'react';

const SkeletonCard = () => (
  <div
    className="card-hover-effect"
    style={{
      border: '1px solid var(--semi-color-border)',
      borderRadius: '12px',
      padding: '20px',
      backgroundColor: 'var(--semi-color-bg-1)',
    }}
  >
    {/* 头部：头像 + 标题 */}
    <div style={{ display: 'flex', alignItems: 'center', marginBottom: '20px' }}>
      <div
        className="skeleton"
        style={{
          width: 40,
          height: 40,
          borderRadius: '50%',
          flexShrink: 0
        }}
      />
      <div
        className="skeleton"
        style={{
          marginLeft: 12,
          width: '70%',
          height: 22,
          borderRadius: 6
        }}
      />
    </div>

    {/* 主要数据行 */}
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      {/* 平均延迟 */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div className="skeleton" style={{ width: 60, height: 18 }} />
        <div className="skeleton" style={{ width: 80, height: 32, borderRadius: 6 }} />
      </div>

      {/* 最小/最大延迟 */}
      <div style={{
        display: 'grid',
        gridTemplateColumns: '1fr 1fr',
        gap: 12,
        paddingTop: 16,
        borderTop: '1px solid var(--semi-color-border)'
      }}>
        <div>
          <div className="skeleton" style={{ width: 40, height: 16, marginBottom: 8 }} />
          <div className="skeleton" style={{ width: 60, height: 20 }} />
        </div>
        <div>
          <div className="skeleton" style={{ width: 40, height: 16, marginBottom: 8 }} />
          <div className="skeleton" style={{ width: 60, height: 20 }} />
        </div>
      </div>

      {/* 调用次数 */}
      <div style={{
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center',
        paddingTop: 16,
        borderTop: '1px solid var(--semi-color-border)'
      }}>
        <div className="skeleton" style={{ width: 60, height: 18 }} />
        <div className="skeleton" style={{ width: 50, height: 20 }} />
      </div>
    </div>
  </div>
);

// 骨架屏网格组件
export const SkeletonGrid = ({ count = 4 }) => (
  <div style={{
    display: 'grid',
    gridTemplateColumns: 'repeat(auto-fill, minmax(320px, 1fr))',
    gap: '16px',
    marginTop: '24px'
  }}>
    {Array.from({ length: count }).map((_, index) => (
      <SkeletonCard key={index} />
    ))}
  </div>
);

// 概览卡片骨架屏
export const SkeletonOverview = () => (
  <div style={{
    display: 'grid',
    gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))',
    gap: '16px',
    marginBottom: '24px'
  }}>
    {Array.from({ length: 4 }).map((_, index) => (
      <div
        key={index}
        className="card-hover-effect"
        style={{
          border: '1px solid var(--semi-color-border)',
          borderRadius: '12px',
          padding: '20px',
          backgroundColor: 'var(--semi-color-bg-1)',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', marginBottom: 16 }}>
          <div className="skeleton" style={{ width: 48, height: 48, borderRadius: '50%' }} />
          <div style={{ marginLeft: 12, flex: 1 }}>
            <div className="skeleton" style={{ width: '60%', height: 16, marginBottom: 8 }} />
            <div className="skeleton" style={{ width: '80%', height: 28 }} />
          </div>
        </div>
      </div>
    ))}
  </div>
);

export default SkeletonCard;
