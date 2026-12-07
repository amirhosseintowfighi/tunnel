// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*muxPC).SetReadDeadline
// address: 0x719a00
// body: available
// range: 0x719a00-0x719b26 inclusive
// range: 0x719b3c-0x719b6d inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x00719aae) */
/* WARNING: Removing unreachable block (ram,0x00719ae9) */
/* Golang function info: {@address 00a64310 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:222
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*muxPC).SetReadDeadline(8,
   struct? {8, 8, 8}) ???
   Golang signature [from_rtti_method]: func (*muxPC) SetReadDeadline(time.Time) error
   Golang method in type {@address 007f2640 *tunnel.muxPC} */

error pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___muxPC__SetReadDeadline
                (pxcloud_next_internal_tunnel_muxPC *self,time_Time param_2)

{
  error eVar1;
  runtime_hchan *prVar2;
  bool bVar3;
  error_itab *peVar4;
  unsafe_Pointer pvVar5;
  undefined1 uStack0000000000000000;
  pxcloud_next_internal_tunnel_muxPC *self_spill;
  time_Time param_2_spill;
  code *local_20;
  sync_Mutex *local_18;
  error_itab *local_10;
  
  peVar4 = (error_itab *)0x0;
  pvVar5 = (unsafe_Pointer)0x0;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  LOCK();
  bVar3 = (self->mu).mu.state == 0;
  if (bVar3) {
    (self->mu).mu.state = 1;
  }
  UNLOCK();
  if (!bVar3) {
    local_10 = peVar4;
    internal/sync::internal_sync___Mutex__lockSlow(&(self->mu).mu);
  }
  local_20 = pxcloud_next_internal_tunnel___muxPC__SetReadDeadline_deferwrap1;
  local_18 = &self->mu;
  local_10 = (error_itab *)&local_20;
  (self->readDeadline).wall = param_2.wall;
  (self->readDeadline).ext = param_2.ext;
  (self->readDeadline).loc = param_2.loc;
  runtime::runtime_closechan(self->changed);
  prVar2 = runtime::runtime_makechan(&chan_struct______Chan_type,0);
  self->changed = prVar2;
  (**(code **)local_10)();
  eVar1.data = pvVar5;
  eVar1.tab = peVar4;
  return eVar1;
}

