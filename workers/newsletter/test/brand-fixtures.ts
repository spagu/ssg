// Fixtures for the look and the texts of the template's pages (#475).

export const BRAND = {
  light: { text: "#3e2723", background: "#fff8e1", button: "#6d4c41", button_text: "#ffffff", heading: "#4e342e", link: "#5d4037" },
  dark: { text: "#efebe9", background: "#3e2723", button: "#ffcc80", button_text: "#3e2723" },
  font: "Georgia, serif",
  header: '<svg role="img" aria-label="Example"></svg>',
};

export const PAGES = {
  page: BRAND,
  pl: {
    confirm_ask: { title: "Jeszcze jedno kliknięcie", text: "Potwierdź, a w piątek przyjdzie pierwszy list.", button: "Tak, chcę listy" },
    unsubscribe_ask: { title: "Na pewno?", html: "<p>Szkoda, że odchodzisz.</p>", button: "Wypisz mnie z Example" },
    unsubscribed: { title: "Do zobaczenia", html: "<p>Nie wyślemy już nic więcej.</p>" },
  },
};
