/*
 * Copyright 2025 coze-dev Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

import { useState } from 'react';

import { Button, Toast, Typography } from '@coze-arch/coze-design';

const API_CONNECTOR_ID = '1024';

interface WebAppPublishEntryProps {
  projectId: string;
  spaceId: string;
}

interface WebAppPublishResponse {
  code?: number;
  msg?: string;
  data?: {
    url?: string;
    config?: {
      slug?: string;
    };
  };
}

const buildWebAppUrl = ({
  slug,
  projectId,
  spaceId,
}: {
  slug: string;
  projectId: string;
  spaceId: string;
}) => {
  const query = new URLSearchParams({
    bot_id: projectId,
    space_id: spaceId,
    connector_id: API_CONNECTOR_ID,
    source: 'publish',
  });
  return `/app/${encodeURIComponent(slug)}?${query.toString()}`;
};

export function WebAppPublishEntry({
  projectId,
  spaceId,
}: WebAppPublishEntryProps) {
  const [loading, setLoading] = useState(false);
  const [webAppUrl, setWebAppUrl] = useState('');

  const openWebApp = (url: string) => {
    window.open(url, '_blank', 'noopener,noreferrer');
  };

  const publishWebApp = async () => {
    try {
      setLoading(true);
      const response = await fetch('/api/web-app/manage/publish', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          bot_id: projectId,
          connector_id: API_CONNECTOR_ID,
        }),
      });
      const result = (await response.json()) as WebAppPublishResponse;
      if (!response.ok || result.code) {
        throw new Error(result.msg || 'Web 应用发布失败');
      }

      const slug = result.data?.config?.slug || result.data?.url?.split('/').pop();
      if (!slug) {
        throw new Error('Web 应用链接生成失败');
      }
      const url = buildWebAppUrl({ slug, projectId, spaceId });
      setWebAppUrl(url);
      Toast.success('Web 应用发布成功');
      openWebApp(url);
    } catch (error) {
      Toast.error(error instanceof Error ? error.message : 'Web 应用发布失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="rounded-[12px] w-[480px] coz-stroke-primary coz-bg-max border border-solid px-[24px] py-[16px] m-auto mb-[48px]">
      <div className="flex items-center justify-between gap-[16px]">
        <div className="min-w-0">
          <div className="text-[14px] font-medium coz-fg-primary leading-[20px]">
            Web 应用
          </div>
          <div className="text-[12px] coz-fg-secondary leading-[18px] mt-[2px]">
            生成普通用户可访问的匿名聊天页面，链接会携带当前智能体参数。
          </div>
          {webAppUrl ? (
            <Typography.Text
              className="mt-[6px] block"
              fontSize="12px"
              link={{ href: webAppUrl, target: '_blank' }}
              ellipsis={{ showTooltip: true }}
            >
              {webAppUrl}
            </Typography.Text>
          ) : null}
        </div>
        <Button
          loading={loading}
          onClick={() => (webAppUrl ? openWebApp(webAppUrl) : publishWebApp())}
        >
          {webAppUrl ? '打开 Web 应用' : '发布 Web 应用'}
        </Button>
      </div>
    </div>
  );
}
