<template>
  <component :is="iconComponent" v-if="iconComponent" class="app-icon" />
</template>

<script setup>
import { computed } from 'vue'
import {
  ArrowUpOutlined,
  ArrowRightOutlined,
  DownOutlined,
  LeftOutlined,
  RightOutlined,
  SearchOutlined,
  UserOutlined,
  CheckOutlined,
  ClockCircleOutlined,
  EyeOutlined,
  PushpinOutlined,
  FlagOutlined,
  FireOutlined,
  BookOutlined,
  TagsOutlined,
  PlusOutlined,
  ExportOutlined,
  SendOutlined,
  CalendarOutlined,
  EditOutlined,
  UnorderedListOutlined,
  PrinterOutlined,
  BarsOutlined,
  BulbOutlined,
  BulbFilled,
  DesktopOutlined,
  GithubOutlined,
  LinkOutlined,
  GlobalOutlined,
  CodeOutlined,
  HomeOutlined,
  StarOutlined,
  CloudOutlined,
  ToolOutlined,
  CloseOutlined,
  ExperimentOutlined,
  RobotOutlined,
  FolderOutlined,
  HistoryOutlined,
  WifiOutlined,
} from '@ant-design/icons-vue'

const ICONS = {
  'arrow-up': ArrowUpOutlined,
  'arrow-right': ArrowRightOutlined,
  'arrow-down': DownOutlined,
  'arrow-left': LeftOutlined,
  'angle-left': LeftOutlined,
  'angle-right': RightOutlined,
  'angle-down': DownOutlined,
  'search': SearchOutlined,
  'user': UserOutlined,
  'user-o': UserOutlined,
  'check': CheckOutlined,
  'clock': ClockCircleOutlined,
  'clock-o': ClockCircleOutlined,
  'eye': EyeOutlined,
  'pin': PushpinOutlined,
  'thumb-tack': PushpinOutlined,
  'flag': FlagOutlined,
  'fire': FireOutlined,
  'book': BookOutlined,
  'tags': TagsOutlined,
  'plus': PlusOutlined,
  'external-link': ExportOutlined,
  'paper-plane': SendOutlined,
  'calendar': CalendarOutlined,
  'calendar-o': CalendarOutlined,
  'edit': EditOutlined,
  'pencil': EditOutlined,
  'list': UnorderedListOutlined,
  'list-ul': UnorderedListOutlined,
  'print': PrinterOutlined,
  'bars': BarsOutlined,
  'close': CloseOutlined,
  'times': CloseOutlined,
  'light': BulbOutlined,
  'sun-o': BulbOutlined,
  'dark': BulbFilled,
  'moon-o': BulbFilled,
  'system': DesktopOutlined,
  'desktop': DesktopOutlined,
  'experiment': ExperimentOutlined,
  'robot': RobotOutlined,
  'folder': FolderOutlined,
  'history': HistoryOutlined,
  'wifi': WifiOutlined,
  'github': GithubOutlined,
  'link': LinkOutlined,
  'global': GlobalOutlined,
  'code': CodeOutlined,
  'home': HomeOutlined,
  'star': StarOutlined,
  'cloud': CloudOutlined,
  'tool': ToolOutlined,
}

const props = defineProps({
  name: { type: String, default: 'link' },
})

const normalize = (v) => String(v || '')
  .trim()
  .replace(/^fa-/, '')
  .replace(/^anticon-/, '')
  .toLowerCase()

const iconComponent = computed(() => ICONS[normalize(props.name)] || LinkOutlined)
</script>
