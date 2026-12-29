/** Traçados em uma grade de 24 x 24, desenhados com contorno. */
export const ICONS = {
  home: 'M3 11l9-8 9 8M5 9.5V21h5v-6h4v6h5V9.5',
  clipboard: 'M9 4H6a1 1 0 0 0-1 1v15a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V5a1 1 0 0 0-1-1h-3M9 2.5h6v4H9zM9 12h6M9 16h4',
  users:
    'M9 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7zM2.5 20v-1a5 5 0 0 1 5-5h3a5 5 0 0 1 5 5v1M16 4.2a3.5 3.5 0 0 1 0 6.6M18.5 14.4a5 5 0 0 1 3 4.6v1',
  car: 'M3 17v-4.5l2.2-6A2 2 0 0 1 7 5h10a2 2 0 0 1 1.8 1.5l2.2 6V17zM3.5 12h17M5 17v2.5M19 17v2.5M7 14.5h1.5M15.5 14.5H17',
  box: 'M12 2.5l8.5 4.7v9.6L12 21.5l-8.5-4.7V7.2zM3.5 7.2L12 12l8.5-4.8M12 12v9.5',
  tags: 'M3 4v7l9 9 7-7-9-9zM7.5 8.5h.01',
  wrench: 'M14.5 6.5a4.5 4.5 0 0 1 6-3l-3 3 .5 2.5 2.5.5 3-3a4.5 4.5 0 0 1-6 6L8 22a2.1 2.1 0 0 1-3-3z',
  cash: 'M2.5 6h19v12h-19zM12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM6 12h.01M18 12h.01',
  calendar: 'M4 5h16v16H4zM4 10h16M8 2.5V7M16 2.5V7',
  settings:
    'M4 7h9M17 7h3M4 17h3M11 17h9M15 9.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5zM9 19.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5z',
  building: 'M5 21V3h14v18M2.5 21h19M9 7h1M14 7h1M9 11h1M14 11h1M10 21v-5h4v5',
  menu: 'M4 6h16M4 12h16M4 18h16',
  close: 'M6 6l12 12M18 6L6 18',
  search: 'M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14zM20.5 20.5L16 16',
  filter: 'M3 5h18M6.5 12h11M10 19h4',
  plus: 'M12 5v14M5 12h14',
  logout: 'M10 4H5v16h5M15 8l4 4-4 4M19 12H9',
  clock: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM12 7v5l3.5 2',
  check: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM8 12l3 3 5-6',
  alert: 'M12 3.5L22 20.5H2zM12 10v4.5M12 17.5h.01',
  up: 'M4 17l6-6 4 4 6-8M15 7h5v5',
  down: 'M4 7l6 6 4-4 6 8M15 17h5v-5',
  edit: 'M4 20l1-4L16 5l3 3L8 19zM13.5 7.5l3 3',
  message: 'M4 20.5l1.3-4.2A8.5 8.5 0 1 1 8.6 19zM8.5 10.5h7M8.5 14h4.5',
  print: 'M7 9V3h10v6M7 17H4V9h16v8h-3M7 14h10v7H7z',
  camera: 'M4 7h3.5L9 4.5h6L16.5 7H20a1 1 0 0 1 1 1v11H3V8a1 1 0 0 1 1-1zM12 16.5a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7z',
} as const

export type IconName = keyof typeof ICONS
