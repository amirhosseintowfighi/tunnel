// rea decompile_all
// name: main.configureTCPCongestion.func2
// address: 0x6e69c0
// body: available
// range: 0x6e69c0-0x6e6a66 inclusive
// range: 0x6e6a68-0x6e6a71 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x6e6a62 to 0x41ca00 runtime.panicdottypeI (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_configureTCPCongestion_func2(string ~r0,error ~r1)

{
  int extraout_RAX;
  int unaff_RDX;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  error in_stack_ffffffffffffffa8;
  undefined1 local_40 [16];
  undefined1 local_30 [16];
  func_uintptr_ *local_20;
  undefined1 *local_18;
  undefined1 *local_10;
  
                    /* Unresolved local var: string actual@[???]
                       Unresolved local var: error getErr@[???]
                       Unresolved local var: syscall.RawConn raw@[???]
                       Unresolved local var: error err@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack();
  }
  local_20 = main_configureTCPCongestion_func2_1;
  local_18 = local_30;
  local_10 = local_40;
  if (*(internal_abi_ITab **)(unaff_RDX + 8) != (internal_abi_ITab *)&PTR_DAT_00ad35f0) {
                    /* WARNING: Subroutine does not return */
    runtime_panicdottypeI
              (*(internal_abi_ITab **)(unaff_RDX + 8),(internal_abi_Type *)&DAT_00a4bf08,
               (internal_abi_Type *)&DAT_00a95ec0);
  }
  net___rawConn__Control(*(net_rawConn **)(unaff_RDX + 0x10),&local_20,in_stack_ffffffffffffffa8);
  if (extraout_RAX == 0) {
    return;
  }
  return;
}

