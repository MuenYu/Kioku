const words = [
  ["# 記憶", "**きおく** · kioku\n\nmemory"],
  ["# 猫", "**ねこ** · neko\n\ncat"],
  ["# 本", "**ほん** · hon\n\nbook"],
  ["# 水", "**みず** · mizu\n\nwater"],
  ["# 学ぶ", "**まなぶ** · manabu\n\nto learn"],
];

kioku.addCommand({
  id: "create",
  title: "Create the Japanese starter deck",
  run() {
    const deck = kioku.addDeck("Japanese starter");
    for (const [front, back] of words) kioku.addCard(deck.id, front, back);
    kioku.toast(`Added ${words.length} cards`);
  },
});
