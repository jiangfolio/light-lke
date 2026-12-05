/**
 * 展示层去掉模型输出的引用标记（角注改由下方 Sources 组件承载）。
 */

const SUPER = /[⁰¹²³⁴⁵⁶⁷⁸⁹]+/g

/**
 * 移除 `[n]` / `<n>` / 上标编号；避开围栏与行内代码。
 */
export function stripCiteMarkers(md: string): string {
  if (!md) return md
  const fenceParts = md.split(/(```[\s\S]*?```)/g)
  return fenceParts
    .map((part, i) => {
      if (i % 2 === 1 && part.startsWith('```')) return part
      const inlineParts = part.split(/(`[^`\n]+`)/g)
      return inlineParts
        .map((seg, j) => {
          if (j % 2 === 1 && seg.startsWith('`')) return seg
          return seg
            .replace(SUPER, '')
            .replace(/<(\d{1,3})>/g, '')
            .replace(/\[(\d{1,3})\](?!\()/g, '')
            .replace(/[ \t]+([，。；！？,.!?;:])/g, '$1')
            .replace(/ {2,}/g, ' ')
        })
        .join('')
    })
    .join('')
}
