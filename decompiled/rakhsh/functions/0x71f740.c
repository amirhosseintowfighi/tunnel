// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*Stats).recordReliableWrite
// address: 0x71f740
// body: available
// range: 0x71f740-0x71f7cc inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a65128 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/telemetry.go:166
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*Stats).recordReliableWrite(8, 8,
   struct? {8, 8}) ???
   Golang signature [params_missing, return_info_missing]: func (*Stats) recordReliableWrite(???)
   ???
   Golang method in type {@address 008006c0 *tunnel.Stats} */

pxcloud_next_internal_tunnel_Stats *
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___Stats__recordReliableWrite
          (pxcloud_next_internal_tunnel_Stats *self)

{
  sync_atomic_Uint64 *psVar1;
  pxcloud_next_internal_tunnel_Stats *ppVar2;
  pxcloud_next_internal_tunnel_Stats *ppVar3;
  int in_RCX;
  pxcloud_next_internal_tunnel_Stats *in_RBX;
  bool bVar4;
  pxcloud_next_internal_tunnel_Stats *self_spill;
  
  LOCK();
  psVar1 = &(self->diag).reliableWrites;
  psVar1->v = psVar1->v + 1;
  UNLOCK();
  LOCK();
  psVar1 = &(self->diag).reliableWriteNS;
  psVar1->v = (int)&(in_RBX->diag).drops[0].v + psVar1->v;
  UNLOCK();
  ppVar2 = (pxcloud_next_internal_tunnel_Stats *)(self->diag).reliableWriteMaxNS.v;
  while (ppVar3 = self, ppVar2 < in_RBX) {
    psVar1 = &(self->diag).reliableWriteMaxNS;
    LOCK();
    ppVar3 = (pxcloud_next_internal_tunnel_Stats *)psVar1->v;
    bVar4 = ppVar2 == ppVar3;
    if (bVar4) {
      psVar1->v = (uint64)in_RBX;
    }
    else {
      ppVar2 = ppVar3;
    }
    UNLOCK();
    ppVar3 = ppVar2;
    if (bVar4) break;
    ppVar2 = (pxcloud_next_internal_tunnel_Stats *)(self->diag).reliableWriteMaxNS.v;
  }
  if (999999 < (int)in_RBX) {
    LOCK();
    psVar1 = &(self->diag).reliableWritesOver1ms;
    ppVar3 = (pxcloud_next_internal_tunnel_Stats *)psVar1->v;
    psVar1->v = psVar1->v + 1;
    UNLOCK();
  }
  if (in_RCX != 0) {
    LOCK();
    psVar1 = &(self->diag).reliableWriteErrors;
    ppVar3 = (pxcloud_next_internal_tunnel_Stats *)psVar1->v;
    psVar1->v = psVar1->v + 1;
    UNLOCK();
  }
  return ppVar3;
}

