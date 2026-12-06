import { colord, extend } from 'colord'
import mixPlugin from 'colord/plugins/mix'

extend([mixPlugin])

/** 主题色与白色按 ratio（0~1）混合，得到浅底色。 */
export function mixWithWhite(hex: string, ratio = 0.88) {
  return colord(hex).mix('#ffffff', ratio).toHex()
}
