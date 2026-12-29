let reviewed = 0;

kioku.onReview(() => {
  reviewed++;
  if (reviewed % 10 === 0) kioku.toast(`${reviewed} cards this session. Keep going!`);
});
