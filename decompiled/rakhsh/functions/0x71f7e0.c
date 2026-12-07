// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*Stats).recordPacerWait
// address: 0x71f7e0
// body: available
// range: 0x71f7e0-0x71f85d inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a65180 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/telemetry.go:181
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*Stats).recordPacerWait(8, 8, 8,
   1) ???
   Golang signature [params_missing, return_info_missing]: func (*Stats) recordPacerWait(???) ???
   Golang method in type {@address 008006c0 *tunnel.Stats} */

void pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___Stats__recordPacerWait
               (pxcloud_next_internal_tunnel_Stats *self)

{
  sync_atomic_Uint64 *psVar1;
  int in_RCX;
  uint64 uVar2;
  int in_RBX;
  char in_DIL;
  bool bVar3;
  pxcloud_next_internal_tunnel_Stats *self_spill;
  
  LOCK();
  psVar1 = &(self->diag).pacerWaits;
  psVar1->v = psVar1->v + 1;
  UNLOCK();
  LOCK();
  psVar1 = &(self->diag).pacerRequestedNS;
  psVar1->v = psVar1->v + in_RBX;
  UNLOCK();
  LOCK();
  psVar1 = &(self->diag).pacerActualNS;
  psVar1->v = psVar1->v + in_RCX;
  UNLOCK();
  if (in_RBX < in_RCX) {
    uVar2 = (self->diag).pacerMaxLateNS.v;
    while (uVar2 < (uint)(in_RCX - in_RBX)) {
      psVar1 = &(self->diag).pacerMaxLateNS;
      LOCK();
      bVar3 = uVar2 == psVar1->v;
      if (bVar3) {
        psVar1->v = in_RCX - in_RBX;
      }
      UNLOCK();
      if (bVar3) break;
      uVar2 = (self->diag).pacerMaxLateNS.v;
    }
  }
  if (in_DIL != '\0') {
    LOCK();
    psVar1 = &(self->diag).pacerCancelled;
    psVar1->v = psVar1->v + 1;
    UNLOCK();
  }
  return;
}

