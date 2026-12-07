// rea decompile_all
// name: pxcloud-next/internal/socketbuffer::pxcloud-next/internal/socketbuffer.ConfigureReceive
// address: 0x70b120
// body: available
// range: 0x70b120-0x70b238 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0070b1a6) */
/* Golang function info: {@address 00a61ce0 "Flags: []"}
   Golang source: pxcloud-next/internal/socketbuffer/receive_linux.go:17
   Golang stacktrace signature: func pxcloud-next/internal/socketbuffer.ConfigureReceive(struct? {8,
   8}) ??? */

undefined1  [24]
pxcloud-next/internal/socketbuffer::pxcloud_next_internal_socketbuffer_ConfigureReceive
          (int param_1,undefined8 param_2)

{
  undefined1 auVar1 [24];
  int extraout_RAX;
  int *piVar2;
  error *peVar3;
  struct___F_uintptr__X0__int__X1__error__ *psVar4;
  int extraout_RCX;
  undefined1 auVar5 [24];
  undefined1 auVar6 [24];
  undefined8 extraout_RBX;
  undefined8 extraout_RDI;
  undefined1 auVar7 [16];
  undefined1 uStack0000000000000000;
  int iStack0000000000000008;
  undefined8 uStack0000000000000010;
  
  iStack0000000000000008 = param_1;
  uStack0000000000000010 = param_2;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  (**(code **)(iStack0000000000000008 + 0x18))(uStack0000000000000010);
  if (extraout_RCX != 0) {
    auVar1._8_8_ = extraout_RDI;
    auVar1._0_8_ = extraout_RCX;
    auVar1._16_8_ = 0;
    return auVar1 << 0x40;
  }
  piVar2 = runtime::runtime_newobject(&int___Int_type);
  peVar3 = runtime::runtime_newobject(&error___Interface_type.Type);
  psVar4 = runtime::runtime_newobject(&struct___F_uintptr__X0__int__X1__error_____Struct_type.Type);
  psVar4->F = (uintptr)pxcloud_next_internal_socketbuffer_ConfigureReceive_func1;
  psVar4->X0 = piVar2;
  psVar4->X1 = peVar3;
  auVar7 = (**(code **)(extraout_RAX + 0x18))(extraout_RBX,psVar4);
  if (auVar7._0_8_ == 0) {
    auVar6._8_8_ = peVar3->tab;
    auVar6._0_8_ = *piVar2;
    auVar6._16_8_ = peVar3->data;
    return auVar6;
  }
  auVar5._8_8_ = auVar7._0_8_;
  auVar5._0_8_ = *piVar2;
  auVar5._16_8_ = auVar7._8_8_;
  return auVar5;
}

