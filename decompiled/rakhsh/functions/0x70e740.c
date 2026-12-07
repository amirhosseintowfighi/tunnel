// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.(*batchUDPConn).ReadFrom.deferwrap1
// address: 0x70e740
// body: available
// range: 0x70e740-0x70e775 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a625a8 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/udp_batch_linux.go:46
   Golang stacktrace signature: [partial] [error] func
   pxcloud-next/internal/carrier.(*batchUDPConn).ReadFrom.deferwrap1() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ???
   Golang method in type *batchUDPConn */

void pxcloud-next/internal/carrier::
     pxcloud_next_internal_carrier___batchUDPConn__ReadFrom_deferwrap1(_closure *_context)

{
  sdword sVar1;
  internal_sync_Mutex *self;
  undefined1 uStack0000000000000000;
  
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  self = (internal_sync_Mutex *)_context[1].F;
  LOCK();
  sVar1 = self->state;
  self->state = self->state + -1;
  UNLOCK();
  if (sVar1 != 1) {
    internal/sync::internal_sync___Mutex__unlockSlow(self);
  }
  return;
}

