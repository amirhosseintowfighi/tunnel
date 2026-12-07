// rea decompile_all
// name: pxcloud-next/internal/entitlement::pxcloud-next/internal/entitlement.readLimited
// address: 0x56d000
// body: available
// range: 0x56d000-0x56d1ba inclusive
// range: 0x56d1e4-0x56d204 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0056d099) */
/* Golang function info: {@address 00a2a3f0 "Flags: []"}
   Golang source: pxcloud-next/internal/entitlement/entitlement.go:105
   Golang stacktrace signature: func pxcloud-next/internal/entitlement.readLimited(struct? {8, 8})
   ??? */

multireturn___byte_error_
pxcloud-next/internal/entitlement::pxcloud_next_internal_entitlement_readLimited
          (char *param_1,int param_2)

{
  undefined1 auVar1 [40];
  undefined1 auVar2 [40];
  io_LimitedReader *piVar3;
  errors_errorString *peVar4;
  undefined8 uVar5;
  undefined8 uVar6;
  string name;
  io_Reader r;
  multireturn_os_File___error_ mVar7;
  multireturn___byte_error_ mVar8;
  undefined1 uStack0000000000000000;
  char *pcStack0000000000000008;
  code *local_20;
  os_File *local_18;
  code **local_10;
  
  uVar5 = 0;
  uVar6 = 0;
  pcStack0000000000000008 = param_1;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  name.len = param_2;
  name.str = pcStack0000000000000008;
  local_10 = (code **)uVar5;
  mVar7 = os::os_OpenFile(name,0,0);
  if (mVar7.~r1.tab != (error_itab *)0x0) {
    auVar1._8_8_ = uVar6;
    auVar1._0_8_ = uVar5;
    auVar1._16_8_ = mVar7.~r1.tab;
    auVar1._24_8_ = mVar7.~r1.data;
    auVar1._32_8_ = 0;
    return (multireturn___byte_error_)(auVar1 << 0x40);
  }
  local_20 = pxcloud_next_internal_entitlement_readLimited_deferwrap1;
  local_10 = &local_20;
  local_18 = mVar7.~r0;
  piVar3 = runtime::runtime_newobject(&io::io_LimitedReader___Struct_type.Type);
  (piVar3->R).tab = (io_Reader_itab *)&os::_os_File__implements__io_Reader__itab;
  (piVar3->R).data = mVar7.~r0;
  piVar3->N = 0x10001;
  r.data = piVar3;
  r.tab = (io_Reader_itab *)&io::_io_LimitedReader__implements__io_Reader__itab;
  mVar8 = io::io_ReadAll(r);
  if (mVar8.~r0.len < 0x10001) {
    (**local_10)();
    return mVar8;
  }
  peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
  (peVar4->s).len = 0x16;
  (peVar4->s).str = &DAT_00825868;
  (**local_10)();
  auVar2._8_8_ = uVar6;
  auVar2._0_8_ = uVar5;
  auVar2._16_8_ = &errors::_errors_errorString__implements__error__itab;
  auVar2._24_8_ = peVar4;
  auVar2._32_8_ = 0;
  return (multireturn___byte_error_)(auVar2 << 0x40);
}

