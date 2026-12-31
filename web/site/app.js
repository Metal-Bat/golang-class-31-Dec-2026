const button = document.querySelector("#clap");
const count = document.querySelector("#claps");

button.onclick = async () => {
  const reply = await fetch("/clap", { method: "POST" });
  if (!reply.ok) return;
  const data = await reply.json();
  count.textContent = data.claps;
  party();
};

function party() {
  const emoji = document.createElement("span");
  emoji.className = "fly";
  emoji.textContent = ["🎉", "👏", "🚀", "🐹"][Math.floor(Math.random() * 4)];
  emoji.style.left = Math.random() * 90 + "vw";
  document.body.append(emoji);
  setTimeout(() => emoji.remove(), 1600);
}
