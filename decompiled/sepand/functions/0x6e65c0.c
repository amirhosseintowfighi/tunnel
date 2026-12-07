// rea decompile_all
// name: main.(*NativeServer).ServeHTTP.func1
// address: 0x6e65c0
// body: available
// range: 0x6e65c0-0x6e66c4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Unknown calling convention -- yet parameter storage is locked */

void main___NativeServer__ServeHTTP_func1(void)

{
  int iVar1;
  int iVar2;
  undefined8 uVar3;
  internal_abi_ITab *~r0;
  undefined8 uVar4;
  runtime_hchan *c;
  undefined8 uVar5;
  undefined8 extraout_RAX;
  int unaff_RDX;
  undefined8 uVar6;
  uint uVar7;
  int iVar8;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  uintptr ctx_itab;
  uint8 *ctx_data;
  undefined1 local_18 [16];
  
                    /* Unresolved local var: chan_error done@[???]
                       Unresolved local var: main.NativeServer * n@[???]
                       Unresolved local var: int lane@[???]
                       Unresolved local var: net/http.Request * r@[???]
                       Unresolved local var: context.Context ctx@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack();
  }
  iVar1 = *(int *)(*(int *)(unaff_RDX + 0x30) + 0x40);
  iVar2 = *(int *)(unaff_RDX + 0x10);
  uVar3 = *(undefined8 *)(unaff_RDX + 0x18);
  ~r0 = *(internal_abi_ITab **)(unaff_RDX + 0x20);
  uVar4 = *(undefined8 *)(unaff_RDX + 0x28);
  c = *(runtime_hchan **)(unaff_RDX + 8);
  uVar5 = *(undefined8 *)(*(int *)(unaff_RDX + 0x30) + 0x48);
  uVar6 = 0;
  if (iVar1 != 0) {
    uVar7 = (uint)*(dword *)(iVar1 + 0x10);
    do {
      iVar8 = (uVar7 & *(uint *)main__typeAssert_6) * 0x10;
      if (*(internal_abi_Type **)(main__typeAssert_6 + iVar8 + 8) ==
          *(internal_abi_Type **)(iVar1 + 8)) {
        uVar6 = *(undefined8 *)(main__typeAssert_6 + iVar8 + 0x10);
        goto LAB_006e6610;
      }
      uVar7 = uVar7 + 1;
    } while (*(internal_abi_Type **)(main__typeAssert_6 + iVar8 + 8) != (internal_abi_Type *)0x0);
    runtime_typeAssert((internal_abi_TypeAssert *)&main__typeAssert_6,
                       *(internal_abi_Type **)(iVar1 + 8),~r0);
    uVar6 = extraout_RAX;
  }
LAB_006e6610:
  local_18 = (**(code **)(*(int *)(iVar2 + 0x1b0) + 0x30))
                       (*(undefined8 *)(iVar2 + 0x1b8),uVar3,~r0,uVar4,uVar6,uVar5);
  runtime_chansend1(c,local_18);
  return;
}

