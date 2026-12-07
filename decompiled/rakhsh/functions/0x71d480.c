// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.runSessionWithIngress.func9
// address: 0x71d480
// body: available
// range: 0x71d480-0x71d52e inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0071d4e3) */
/* Golang function info: {@address 00a647d8 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:291
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.runSessionWithIngress.func9(8) ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

void pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_runSessionWithIngress_func9
               (_closure *_context)

{
  sync_WaitGroup *self;
  chan_error prVar1;
  func___error *in_RAX;
  struct___F_uintptr__X0__sync_WaitGroup__X1_func___error__X2_chan_error__ *fn;
  undefined1 uStack0000000000000000;
  func___error *pfStack0000000000000008;
  
  pfStack0000000000000008 = in_RAX;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  self = (sync_WaitGroup *)_context[1].F;
  prVar1 = (chan_error)_context[2].F;
  sync::sync___WaitGroup__Add(self);
  fn = runtime::runtime_newobject
                 (&struct___F_uintptr__X0__sync_WaitGroup__X1_func___error__X2_chan_error_____Struct_type
                   .Type);
  fn->F = (uintptr)pxcloud_next_internal_tunnel_runSessionWithIngress_func9_1;
  fn->X0 = self;
  fn->X1 = pfStack0000000000000008;
  fn->X2 = prVar1;
  runtime::runtime_newproc((runtime_funcval *)fn);
  return;
}

