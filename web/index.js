window.onload = () => {
	console.log('Web app loaded');
};

document.addEventListener('DOMContentLoaded', function() {
  const input = document.getElementById('wordInput');
  const btn = document.getElementById('genBtn');
  const img = document.getElementById('wordImg');

  function generateImage() {
    const word = input.value.trim();
    if (!word) return;
    img.style.display = 'none';
    img.src = '';
    fetch(`/api/gen-word-img?word=${encodeURIComponent(word)}`)
      .then(res => {
        if (!res.ok) throw new Error('Failed to generate image');
        return res.blob();
      })
      .then(blob => {
        img.src = URL.createObjectURL(blob);
        img.style.display = '';
      })
      .catch(() => {
        img.style.display = 'none';
        alert('Could not generate image');
      });
  }

  btn.addEventListener('click', generateImage);
  input.addEventListener('keydown', function(e) {
    if (e.key === 'Enter') generateImage();
  });
});
