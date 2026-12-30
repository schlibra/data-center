<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  HomeOutline as HomeIcon,
  PlanetOutline as FrpAuthIcon,
  KeyOutline as TokenIcon,
  GlobeOutline as PortIcon,
  DesktopOutline as ClientIcon,
  RepeatOutline as ProxyIcon,
  PersonOutline as UserIcon,
  SaveOutline as ConfigIcon,
  PlanetSharp as FrpAdminIcon,
  SettingsOutline as AdminIcon,
  PeopleOutline as GroupIcon,
  LockClosedOutline as PermissionIcon,
  MailOutline as MailIcon,
  ListOutline as ListIcon,
  AlbumsOutline as InfoIcon,
  MailOpenOutline as OutlookIcon,
  CodeSlashOutline as DeveloperIcon,
  RocketOutline as OpenVPNIcon,
  FolderOpenOutline as IPGroupIcon,
  AppsOutline as AppsIcon,
  InformationCircleOutline as InfoCircleIcon,
  ServerOutline as ServerIcon,
  OpenOutline as OpenIcon,
} from '@vicons/ionicons5'
import ProxmoxIcon from '@/components/icons/IconProxmox.vue'
import { useUserStore, useMenuCollapseStore } from '@/stores'
import { getConfig } from '@/api/config.js'
import { useConfigStore } from '@/stores/'
import { event } from '@/utils/event.js'
import { useMessage } from '@/utils/feedback.js'

const route = useRoute()
const config = useConfigStore()
const menuCollapse = useMenuCollapseStore()
const user = useUserStore()
const message = useMessage()

const menuOptions = computed(() => [
  {
    label: '首页',
    key: '/',
    icon: HomeIcon,
  },
  {
    label: '快速登录',
    icon: OpenIcon,
    show: user.hasPermission('menu.autologin') && !!config.config['autologin.enable'],
    key: '/autologin',
  },
  {
    label: '快速登录（管理员）',
    icon: OpenIcon,
    show: user.hasPermission('menu.autologin') && !!config.config['autologin.enable'],
    key: '/autologin/admin',
  },
  {
    label: 'Frp',
    icon: FrpAuthIcon,
    key: '/frp',
    show: user.hasPermission('menu.frp') && !!config.config['frp.enable'],
    children: [
      {
        label: 'Token管理',
        icon: TokenIcon,
        show: user.hasPermission('frp.token.get'),
        key: '/frp/token',
      },
      {
        label: '端口规则管理',
        icon: PortIcon,
        show: user.hasPermission('frp.rule.get'),
        key: '/frp/rule',
      },
      {
        label: '客户端管理',
        icon: ClientIcon,
        show: user.hasPermission('frp.api.client'),
        key: '/frp/client',
      },
      {
        label: '映射管理',
        icon: ProxyIcon,
        show: user.hasPermission('frp.api.proxy'),
        key: '/frp/proxy',
      },
      {
        label: '配置生成',
        icon: ConfigIcon,
        key: '/frp/config',
      },
    ],
  },
  {
    label: 'Frp（管理员）',
    key: '/frp/admin',
    show: user.isAdmin && !!config.config['frp.enable'],
    icon: FrpAdminIcon,
    children: [
      {
        label: 'Token管理',
        icon: TokenIcon,
        key: '/frp/admin/token',
      },
      {
        label: '端口规则管理',
        icon: PortIcon,
        key: '/frp/admin/rule',
      },
      {
        label: '客户端管理',
        icon: ClientIcon,
        key: '/frp/admin/client',
      },
      {
        label: '映射管理',
        icon: ProxyIcon,
        key: '/frp/admin/proxy',
      },
    ],
  },
  {
    label: 'OpenVPN管理',
    key: '/openvpn',
    show: user.hasPermission('menu.openvpn') && !!config.config['openvpn.enable'],
    icon: OpenVPNIcon,
    children: [
      {
        label: '用户管理',
        key: '/openvpn/user',
        icon: UserIcon,
      },
      {
        label: 'IP组管理',
        key: '/openvpn/group',
        icon: IPGroupIcon
      },
      {
        label: '客户端管理',
        key: '/openvpn/client',
        icon: ClientIcon
      }
    ]
  },
  {
    label: 'Proxmox VE管理',
    key: '/pve',
    show: user.isAdmin && !!config.config['proxmox.enable'],
    icon: ProxmoxIcon,
    children: [
      {
        label: '节点管理',
        key: '/pve/node',
        icon: ServerIcon
      },
      {
        label: 'QEMU管理',
        key: '/pve/qemu',
        icon: ClientIcon
      },
      {
        label: 'LXC管理',
        key: '/pve/lxc',
        icon: ClientIcon
      }
    ]
  },
  {
    label: '邮箱管理',
    key: '/mail',
    show: user.hasPermission('menu.mail') && !!config.config['mail.enable'],
    icon: MailIcon,
    children: [
      {
        label: '域名管理',
        key: '/mail/domain',
        icon: ListIcon,
      },
      {
        label: '邮箱列表',
        key: '/mail/list',
        icon: ListIcon,
      },
      {
        label: '邮件管理',
        key: '/mail/message',
        icon: InfoIcon,
      },
    ],
  },
  {
    label: 'Outlook管理',
    key: '/outlook',
    show: user.hasPermission('menu.outlook') && !!config.config['outlook.enable'],
    icon: OutlookIcon,
    children: [
      {
        label: '分组管理',
        key: '/outlook/domain',
        icon: ListIcon
      },
      {
        label: '邮箱列表',
        key: '/outlook/list',
        icon: ListIcon,
      },
      {
        label: '邮件管理',
        key: '/outlook/message',
        icon: InfoIcon,
      },
    ],
  },
  {
    label: '管理员设置',
    key: '/admin',
    show: user.isAdmin,
    icon: AdminIcon,
    children: [
      {
        label: '用户管理',
        key: '/admin/user',
        icon: UserIcon,
      },
      {
        label: '用户组管理',
        key: '/admin/group',
        icon: GroupIcon,
      },
      {
        label: '权限管理',
        key: '/admin/permission',
        icon: PermissionIcon,
      },
      {
        label: '系统设置',
        key: '/admin/system',
        icon: AppsIcon
      },
      {
        label: '所有设置',
        key: '/admin/settings',
        icon: ListIcon
      },
      {
        label: '版本管理',
        key: '/admin/version',
        icon: InfoCircleIcon
      }
    ],
  },
  {
    label: '用户中心',
    icon: UserIcon,
    key: '/user',
  },
  {
    label: '开发者功能',
    icon: DeveloperIcon,
    key: '/developer',
    show: user.hasPermission('menu.developer'),
  },
])

const visibleOptions = computed(() =>
  menuOptions.value
    .filter((item) => item.show !== false)
    .map((item) =>
      item.children
        ? { ...item, children: item.children.filter((child) => child.show !== false) }
        : item
    )
)

const opened = ref([])
watch(
  () => route.path,
  (path) => {
    const group = visibleOptions.value.find((item) =>
      item.children ? item.children.some((child) => child.key === path) : false
    )
    if (group) {
      opened.value = [group.key]
    }
  },
  { immediate: true }
)

function onOpenedChange(value) {
  opened.value = value
  if (menuCollapse.collapse && value.length > 0) {
    menuCollapse.collapse = false
  }
}

async function loadConfig(key) {
  let [status, data] = await getConfig(key)
  if (!status) {
    message.error(`加载配置失败：${data}`)
  } else {
    try {
      config.config[key] = parseInt(data)
    } catch (e) {
      config.config[key] = data
    }
  }
}
async function loadDataList() {
  await loadConfig('frp.enable')
  await loadConfig('openvpn.enable')
  await loadConfig('mail.enable')
  await loadConfig('outlook.enable')
  await loadConfig('proxmox.enable')
  await loadConfig('autologin.enable')
}

onMounted(() => {
  loadDataList()
  event.on('trigger-menu-refresh', loadDataList)
})
onUnmounted(() => {
  event.off('trigger-menu-refresh', loadDataList)
})
</script>

<template>
  <v-navigation-drawer
    :rail="menuCollapse.collapse"
    :width="240"
    :rail-width="56"
    permanent
    border="end"
    color="surface"
  >
    <v-list
      :opened="opened"
      nav
      density="compact"
      color="primary"
      class="menu py-3"
      @update:opened="onOpenedChange"
    >
      <template v-for="item in visibleOptions" :key="item.key">
        <v-list-group v-if="item.children" :value="item.key">
          <template #activator="{ props }">
            <v-list-item v-bind="props" :title="item.label">
              <template #prepend>
                <v-icon :icon="item.icon" />
              </template>
            </v-list-item>
          </template>
          <v-list-item
            v-for="child in item.children"
            :key="child.key"
            :to="child.key"
            :title="child.label"
            color="primary"
            @click="event.emit('trigger-menu-refresh')"
          >
            <template #prepend>
              <v-icon :icon="child.icon" />
            </template>
          </v-list-item>
        </v-list-group>
        <v-list-item
          v-else
          :to="item.key"
          :title="item.label"
          color="primary"
          @click="event.emit('trigger-menu-refresh')"
        >
          <template #prepend>
            <v-icon :icon="item.icon" />
          </template>
        </v-list-item>
      </template>
    </v-list>
  </v-navigation-drawer>
</template>

<style scoped>
.menu {
  min-height: 100%;
}
</style>
