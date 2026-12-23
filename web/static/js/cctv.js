const cameraDetailDialog = document.getElementById('cameraDetailDialog');
document.querySelectorAll('[data-camera-detail]').forEach((button) => {
  button.addEventListener('click', () => {
    const id = button.dataset.cameraDetail;
    const source = document.getElementById(`cameraDetailContent-${id}`);
    if (!source || !cameraDetailDialog) return;
    const body = cameraDetailDialog.querySelector('[data-camera-detail-body]');
    body.replaceChildren(source.content.cloneNode(true));
    cameraDetailDialog.querySelector('[data-camera-detail-edit]').href = `/cctv/cameras/${id}`;
    cameraDetailDialog.querySelector('[data-camera-detail-edit-label]').textContent = source.dataset.hasDetails === 'true' ? 'Edit detail' : 'Lengkapi detail';
    cameraDetailDialog.showModal();
    body.scrollTop = 0;
  });
});

document.querySelectorAll('[data-cctv-form]').forEach((form) => {
  const store = form.querySelector('[data-cctv-store]');
  const operation = form.querySelector('[data-cctv-operation]');
  const schedule = form.querySelector('[data-cctv-schedule]');
  const updateStore = () => {
    form.querySelectorAll('[data-cctv-dependent]').forEach((select) => {
      for (const option of select.options) {
        if (!option.value) continue;
        const matches = option.dataset.storeId === store.value;
        option.hidden = !matches;
        option.disabled = !matches;
        if (!matches && option.selected) select.value = '';
      }
      select.disabled = !store.value;
    });
  };
  const updateSchedule = () => { schedule.required = operation.value !== '24H'; };
  store.addEventListener('change', updateStore);
  operation.addEventListener('change', updateSchedule);
  updateStore();
  updateSchedule();
});
