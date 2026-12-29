const blanks = /\{\{(.+?)\}\}/g;

kioku.onRender(({ front, back }) => {
  const answer = front.replace(blanks, "**$1**");
  if (answer === front) return; // no blanks on this card

  return {
    front: front.replace(blanks, "**[ … ]**"),
    back: back ? `${answer}\n\n${back}` : answer,
  };
});
